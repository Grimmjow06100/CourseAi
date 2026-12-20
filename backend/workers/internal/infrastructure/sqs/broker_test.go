package sqs

import (
	"testing"
	"time"
)

func TestVisibilitySeconds(t *testing.T) {
	for _, tt := range []struct {
		duration time.Duration
		seconds  int32
	}{{-time.Second, 0}, {0, 0}, {100 * time.Millisecond, 1}, {time.Minute, 60}, {13 * time.Hour, 43200}} {
		if got := visibilitySeconds(tt.duration); got != tt.seconds {
			t.Errorf("visibilitySeconds(%s) = %d, want %d", tt.duration, got, tt.seconds)
		}
	}
}
