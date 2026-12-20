package config

import "testing"

func TestSQSConfigValidate(t *testing.T) {
	tests := []struct {
		name        string
		queueURL    string
		endpoint    string
		caFile      string
		credentials string
		wantErr     bool
	}{
		{name: "no queue", wantErr: true},
		{name: "AWS Standard", queueURL: "https://sqs.us-east-1.amazonaws.com/123456789012/jobs"},
		{name: "AWS FIFO", queueURL: "https://sqs.us-east-1.amazonaws.com/123456789012/jobs.fifo", wantErr: true},
		{name: "other AWS region", queueURL: "https://sqs.us-west-2.amazonaws.com/123456789012/jobs", wantErr: true},
		{name: "external endpoint", queueURL: "https://example.org/123/jobs", endpoint: "https://example.org", caFile: "test.pem", wantErr: true},
		{name: "loopback", queueURL: "https://127.0.0.1:9297/000000000000/jobs", endpoint: "https://127.0.0.1:9297", caFile: "test.pem"},
		{name: "unexpected local queue origin", queueURL: "https://127.0.0.1:9298/000000000000/jobs", endpoint: "https://127.0.0.1:9297", caFile: "test.pem", wantErr: true},
		{name: "missing local CA", queueURL: "https://127.0.0.1:9297/000000000000/jobs", endpoint: "https://127.0.0.1:9297", wantErr: true},
		{name: "emulator credentials on AWS", queueURL: "https://sqs.us-east-1.amazonaws.com/123456789012/jobs", credentials: "test.ini", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := SQSConfig{Region: "us-east-1", QueueURL: tt.queueURL,
				Endpoint: tt.endpoint, CAFile: tt.caFile, CredentialsFile: tt.credentials}
			if err := cfg.Validate(); (err != nil) != tt.wantErr {
				t.Fatalf("Validate() = %v, want error %v", err, tt.wantErr)
			}
		})
	}
}
