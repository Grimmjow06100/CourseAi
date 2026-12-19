package jobs

import (
	"errors"
	"testing"
)

func TestDefaultWorkerConfigIsValid(t *testing.T) {
	t.Parallel()
	if err := DefaultWorkerConfig().Validate(); err != nil {
		t.Fatalf("default config: %v", err)
	}
}

func TestConfigRejectsUnsafeHeartbeat(t *testing.T) {
	t.Parallel()
	cfg := DefaultWorkerConfig()
	cfg.HeartbeatInterval = cfg.LeaseDuration / 2
	if err := cfg.Validate(); !errors.Is(err, ErrInvalidWorkerConfig) {
		t.Fatalf("error = %v, want ErrInvalidWorkerConfig", err)
	}
}
