package config

import "testing"

func TestLoadWorkerSelectsSQSTransport(t *testing.T) {
	setWorkerEnvironment(t)
	t.Setenv("GENERATION_QUEUE_TRANSPORT", " SQS ")
	t.Setenv("GENERATION_SQS_REGION", "us-east-1")
	t.Setenv("GENERATION_SQS_QUEUE_URL", "https://sqs.us-east-1.amazonaws.com/123456789012/jobs")
	cfg, err := LoadWorker()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SQS.Transport != TransportSQS || cfg.SQS.QueueURL == "" {
		t.Fatal("worker transport settings were not loaded")
	}
}

func TestSQSConfigValidate(t *testing.T) {
	tests := []struct {
		name        string
		transport   string
		queueURL    string
		endpoint    string
		caFile      string
		credentials string
		wantErr     bool
	}{
		{name: "Postgres default", transport: TransportPostgres},
		{name: "unknown transport", transport: "other", wantErr: true},
		{name: "no queue", transport: TransportSQS, wantErr: true},
		{name: "AWS Standard", transport: TransportSQS, queueURL: "https://sqs.us-east-1.amazonaws.com/123456789012/jobs"},
		{name: "AWS FIFO", transport: TransportSQS, queueURL: "https://sqs.us-east-1.amazonaws.com/123456789012/jobs.fifo", wantErr: true},
		{name: "other AWS region", transport: TransportSQS, queueURL: "https://sqs.us-west-2.amazonaws.com/123456789012/jobs", wantErr: true},
		{name: "external endpoint", transport: TransportSQS, queueURL: "https://example.org/123/jobs", endpoint: "https://example.org", caFile: "test.pem", wantErr: true},
		{name: "loopback", transport: TransportSQS, queueURL: "https://127.0.0.1:9297/000000000000/jobs", endpoint: "https://127.0.0.1:9297", caFile: "test.pem"},
		{name: "unexpected local queue origin", transport: TransportSQS, queueURL: "https://127.0.0.1:9298/000000000000/jobs", endpoint: "https://127.0.0.1:9297", caFile: "test.pem", wantErr: true},
		{name: "missing local CA", transport: TransportSQS, queueURL: "https://127.0.0.1:9297/000000000000/jobs", endpoint: "https://127.0.0.1:9297", wantErr: true},
		{name: "emulator credentials on AWS", transport: TransportSQS, queueURL: "https://sqs.us-east-1.amazonaws.com/123456789012/jobs", credentials: "test.ini", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := SQSConfig{Transport: tt.transport, Region: "us-east-1", QueueURL: tt.queueURL,
				Endpoint: tt.endpoint, CAFile: tt.caFile, CredentialsFile: tt.credentials}
			if err := cfg.Validate(); (err != nil) != tt.wantErr {
				t.Fatalf("Validate() = %v, want error %v", err, tt.wantErr)
			}
		})
	}
}
