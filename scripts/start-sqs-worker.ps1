#requires -Version 7.3
[CmdletBinding()]
param(
    [ValidateRange(1, 65535)]
    [int]$Port = 9297,
    [ValidatePattern('^[a-zA-Z0-9_-]{1,67}$')]
    [string]$QueueName = 'course-ai-generation-local',
    [string]$EmulatorDirectory,
    [ValidateSet('worker', 'api', 'dlq')]
    [string]$Service = 'worker',
    [switch]$SetupOnly
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$endpoint = "https://127.0.0.1:$Port"
$region = 'us-east-1'
if (-not $EmulatorDirectory) {
    $EmulatorDirectory = Join-Path $root ".local/.aws/emulator/$Port"
    if (-not (Test-Path -LiteralPath (Join-Path $EmulatorDirectory 'ca.pem') -PathType Leaf)) {
        $EmulatorDirectory = Join-Path $HOME ".aws/emulator/$Port"
    }
}
$caFile = Join-Path $EmulatorDirectory 'ca.pem'
$credentialsFile = Join-Path $EmulatorDirectory 'emulator_credentials'
$configFile = Join-Path $EmulatorDirectory 'config'
foreach ($file in @($caFile, $credentialsFile, $configFile)) {
    if (-not (Test-Path -LiteralPath $file -PathType Leaf)) {
        throw "Fichier de cet AWS Emulator introuvable : $file"
    }
}
$caFile = (Resolve-Path -LiteralPath $caFile).ProviderPath
$credentialsFile = (Resolve-Path -LiteralPath $credentialsFile).ProviderPath
$configFile = (Resolve-Path -LiteralPath $configFile).ProviderPath
$aws = (Get-Command aws -CommandType Application).Source
$awsOptions = @('--endpoint-url', $endpoint, '--ca-bundle', $caFile, '--region', $region,
    '--no-cli-pager', '--cli-connect-timeout', '5', '--cli-read-timeout', '10', '--output', 'text')

function Invoke-EmulatorAws([string[]]$Arguments) {
    $result = & $aws @awsOptions @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "Échec de AWS CLI ($($Arguments[0]) $($Arguments[1])). Vérifiez que l’émulateur local utilise ces fichiers."
    }
    return $result
}

# Attributes are set after the creation: create-queue refuses an existing queue whose attributes differ.
function New-EmulatorQueue([string]$Name, [hashtable]$Attributes) {
    $url = [string](Invoke-EmulatorAws @('sqs', 'create-queue', '--queue-name', $Name, '--query', 'QueueUrl'))
    if ($url.Trim() -cne "$endpoint/000000000000/$Name") {
        throw "URL inattendue pour la file SQS locale $Name."
    }
    Invoke-EmulatorAws @('sqs', 'set-queue-attributes', '--queue-url', $url.Trim(),
        '--attributes', ($Attributes | ConvertTo-Json -Compress)) | Out-Null
    return $url.Trim()
}

function Set-ProcessSetting([string]$Name, $Value) {
    if ($null -eq $Value) {
        Remove-Item -LiteralPath "Env:$Name" -ErrorAction SilentlyContinue
        return
    }
    [Environment]::SetEnvironmentVariable($Name, $Value, 'Process')
}

function Invoke-WithProcessSettings([hashtable]$Settings, [scriptblock]$Action) {
    $previous = @{}
    try {
        foreach ($name in $Settings.Keys) {
            $previous[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
            Set-ProcessSetting $name $Settings[$name]
        }
        & $Action
    } finally {
        foreach ($name in $previous.Keys) {
            Set-ProcessSetting $name $previous[$name]
        }
    }
}

$emulatorAwsSettings = @{
    AWS_CONFIG_FILE = $configFile
    AWS_SHARED_CREDENTIALS_FILE = $credentialsFile
    AWS_CA_BUNDLE = $caFile
    AWS_EC2_METADATA_DISABLED = 'true'
}
foreach ($name in @(
    'AWS_ACCESS_KEY_ID', 'AWS_SECRET_ACCESS_KEY', 'AWS_SESSION_TOKEN', 'AWS_SECURITY_TOKEN',
    'AWS_PROFILE', 'AWS_DEFAULT_PROFILE', 'AWS_WEB_IDENTITY_TOKEN_FILE', 'AWS_ROLE_ARN',
    'AWS_ROLE_SESSION_NAME', 'AWS_CONTAINER_CREDENTIALS_RELATIVE_URI',
    'AWS_CONTAINER_CREDENTIALS_FULL_URI', 'AWS_CONTAINER_AUTHORIZATION_TOKEN',
    'AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE'
)) {
    $emulatorAwsSettings[$name] = $null
}

# A message keeps its original age in the dead-letter queue, which therefore retains messages longer (14 days).
function New-QueueWithRedrive([string]$Name, [int]$MaxReceiveCount) {
    $deadLetterName = "$Name-dlq"
    $deadLetterUrl = New-EmulatorQueue $deadLetterName @{ MessageRetentionPeriod = '1209600' }
    $deadLetterArn = [string](Invoke-EmulatorAws @('sqs', 'get-queue-attributes',
        '--queue-url', $deadLetterUrl, '--attribute-names', 'QueueArn', '--query', 'Attributes.QueueArn'))
    if ($deadLetterArn.Trim() -cne "arn:aws:sqs:${region}:000000000000:$deadLetterName") {
        throw 'ARN inattendu pour la file locale des messages en échec.'
    }
    $redrive = [ordered]@{ deadLetterTargetArn = $deadLetterArn.Trim(); maxReceiveCount = $MaxReceiveCount } |
        ConvertTo-Json -Compress
    New-EmulatorQueue $Name @{ RedrivePolicy = $redrive; MessageRetentionPeriod = '345600' }
}

$queues = Invoke-WithProcessSettings $emulatorAwsSettings {
    $account = [string](Invoke-EmulatorAws @('sts', 'get-caller-identity', '--query', 'Account'))
    if ($account.Trim() -ne '000000000000') {
        throw "Le compte AWS Emulator local n’a pas été confirmé."
    }

    [pscustomobject]@{
        CommandQueue = New-QueueWithRedrive "$QueueName-commands" 5
        # The API retries a result every minute: 20 receptions ride out a 20-minute database outage.
        ResultQueue = New-QueueWithRedrive "$QueueName-results" 20
    }
}
if ($Service -eq 'dlq') {
    Invoke-WithProcessSettings $emulatorAwsSettings {
        foreach ($queue in $queues.CommandQueue, $queues.ResultQueue) {
            $count = [string](Invoke-EmulatorAws @('sqs', 'get-queue-attributes', '--queue-url', "$queue-dlq",
                '--attribute-names', 'ApproximateNumberOfMessages', '--query', 'Attributes.ApproximateNumberOfMessages'))
            [pscustomobject]@{ DeadLetterQueue = "$queue-dlq"; Messages = [int]$count }
        }
    }
    return
}

Write-Output $queues
if ($SetupOnly) {
    return
}

if ($Service -eq 'api') {
    Invoke-WithProcessSettings @{
        SQS_COMMAND_QUEUE_URL = $queues.CommandQueue
        SQS_RESULT_QUEUE_URL = $queues.ResultQueue
        SQS_ENDPOINT = $endpoint
        SQS_REGION = $region
        SQS_CA_FILE = $caFile
        SQS_CREDENTIALS_FILE = $credentialsFile
    } {
        Push-Location (Join-Path $root 'backend/api')
        try {
            & .\mvnw.cmd spring-boot:run '-Dspring-boot.run.profiles=dev'
            if ($LASTEXITCODE -ne 0) {
                throw "L’API Spring s’est arrêtée avec le code $LASTEXITCODE."
            }
        } finally {
            Pop-Location
        }
    }
    return
}

# SQS loads its emulator credentials explicitly from the files above.
Invoke-WithProcessSettings @{
    COURSE_AI_ENV_FILE = Join-Path $root 'backend/workers/.env'
    GENERATION_SQS_ENDPOINT = $endpoint
    GENERATION_SQS_REGION = $region
    GENERATION_SQS_CA_FILE = $caFile
    GENERATION_SQS_CREDENTIALS_FILE = $credentialsFile
    GENERATION_SQS_QUEUE_URL = $queues.CommandQueue
    SQS_RESULT_QUEUE_URL = $queues.ResultQueue
} {
    Push-Location (Join-Path $root 'backend/workers')
    try {
        & go run ./cmd/worker
        if ($LASTEXITCODE -ne 0) {
            throw "Le worker s’est arrêté avec le code $LASTEXITCODE."
        }
    } finally {
        Pop-Location
    }
}
