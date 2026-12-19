[CmdletBinding()]
param()

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$repoRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))

function Write-Section {
    param([Parameter(Mandatory)][string]$Title)

    Write-Output ""
    Write-Output "## $Title"
}

function Get-EnvNames {
    param([Parameter(Mandatory)][string]$Path)

    if (-not (Test-Path -LiteralPath $Path)) {
        return @()
    }

    return @(
        Get-Content -LiteralPath $Path |
            Where-Object { $_ -match '^([A-Z][A-Z0-9_]*)=' } |
            ForEach-Object { $Matches[1] }
    )
}

Push-Location $repoRoot
try {
    $branch = git branch --show-current
    if ($LASTEXITCODE -ne 0) {
        throw 'Unable to read the current Git branch.'
    }
    if (-not $branch) {
        $branch = 'detached HEAD'
    }
    $commit = (git rev-parse HEAD).Trim()
    $lastCommit = (git log -1 --date=iso-strict --pretty=format:'%h %ad %s').Trim()
    $status = @(git status --short)

    $api = 'backend/api'
    $workers = 'backend/workers'
    $pom = [xml](Get-Content -Raw -LiteralPath "$api/pom.xml")
    $javaVersion = $pom.project.properties.'java.version'
    $springBootVersion = $pom.project.parent.version
    $goMod = Get-Content -Raw -LiteralPath "$workers/go.mod"
    $goVersion = [regex]::Match($goMod, '(?m)^go\s+(\S+)').Groups[1].Value
    $packageJson = Get-Content -Raw -LiteralPath 'frontend/package.json' | ConvertFrom-Json
    $nodeVersion = $packageJson.engines.node
    $composePath = "$api/compose.yaml"
    $compose = Get-Content -Raw -LiteralPath $composePath
    $postgresImage = [regex]::Match($compose, '(?m)^\s*image:\s*(postgres:\S+)').Groups[1].Value

    $migrationDir = 'backend/api/src/main/resources/db/migration'
    $migrations = @(Get-ChildItem -LiteralPath $migrationDir -Filter '*.sql' | Sort-Object Name)
    $latestMigration = if ($migrations.Count -gt 0) { $migrations[-1].Name } else { 'none' }

    $openApiPath = "$api/src/main/resources/static/openapi.json"
    $openApi = Get-Content -Raw -LiteralPath $openApiPath | ConvertFrom-Json
    $pathCount = @($openApi.paths.PSObject.Properties).Count
    $httpMethods = @('get', 'post', 'put', 'patch', 'delete', 'head', 'options', 'trace')
    $operationCount = 0
    foreach ($path in $openApi.paths.PSObject.Properties) {
        $operationCount += @(
            $path.Value.PSObject.Properties |
                Where-Object { $httpMethods -contains $_.Name.ToLowerInvariant() }
        ).Count
    }

    $requiredDocs = @(
        'AGENTS.md',
        'docs/README.md',
        'docs/context-bootstrap.md',
        'docs/cloud-native-baseline.md',
        'docs/ai-change-log.md',
        'backend/AGENTS.md',
        'backend/README.md',
        "$workers/README.md",
        'frontend/AGENTS.md',
        'frontend/docs/architecture.md'
    )
    $missingDocs = @($requiredDocs | Where-Object { -not (Test-Path -LiteralPath $_) })

    $infraEnvNames = @(Get-EnvNames 'backend/infrastructure/.env.example')
    $apiEnvNames = @(Get-EnvNames "$api/.env.example")
    $workerEnvNames = @(Get-EnvNames 'backend/workers/.env.example')
    $frontendEnvNames = @(Get-EnvNames 'frontend/.env.example')

    Write-Output '# Course AI context report'
    Write-Output ''
    Write-Output "Generated: $((Get-Date).ToString('o'))"
    Write-Output 'Safety: this report reads environment-variable names from examples, never local `.env` values.'

    Write-Section 'Git'
    Write-Output "- Branch: ``$branch``"
    Write-Output "- Commit: ``$commit``"
    Write-Output "- Last commit: $lastCommit"
    if ($status.Count -eq 0) {
        Write-Output '- Working tree: clean'
    }
    else {
        Write-Output "- Working tree: $($status.Count) changed path(s)"
        $status | ForEach-Object { Write-Output "  - ``$($_.Trim())``" }
    }

    Write-Section 'Runtime inventory'
    Write-Output "- Spring API: ``$api`` (Spring Boot ``$springBootVersion``, Java ``$javaVersion``)"
    Write-Output "- Go worker module: ``$workers`` (Go ``$goVersion``)"
    Write-Output "- Worker entry point: ``$workers/cmd/worker``"
    Write-Output "- Node declared: ``$nodeVersion``"
    Write-Output "- Local PostgreSQL image: ``$postgresImage`` in ``$composePath``"
    Write-Output "- Flyway migrations in ``$migrationDir``: $($migrations.Count), latest ``$latestMigration``"
    Write-Output "- OpenAPI reference: ``$openApiPath`` ($pathCount paths, $operationCount operations)"

    Write-Section 'Configuration contract'
    Write-Output "- Infrastructure example variables ($($infraEnvNames.Count)): $($infraEnvNames -join ', ')"
    Write-Output "- API example variables ($($apiEnvNames.Count)): $($apiEnvNames -join ', ')"
    Write-Output "- Worker example variables ($($workerEnvNames.Count)): $($workerEnvNames -join ', ')"
    Write-Output "- Frontend example variables ($($frontendEnvNames.Count)): $($frontendEnvNames -join ', ')"

    Write-Section 'Documentation contract'
    if ($missingDocs.Count -eq 0) {
        Write-Output '- Required entry points: present'
    }
    else {
        Write-Output "- Missing entry points: $($missingDocs -join ', ')"
    }

    Write-Section 'Next reading'
    Write-Output '1. `AGENTS.md`'
    Write-Output '2. `docs/context-bootstrap.md`'
    Write-Output '3. `backend/README.md` for the migration and local commands, or `frontend/docs/architecture.md` for the SPA'
    Write-Output '4. `docs/cloud-native-baseline.md` for historical AWS findings'

    if ($missingDocs.Count -gt 0) {
        exit 1
    }
}
finally {
    Pop-Location
}
