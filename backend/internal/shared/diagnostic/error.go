package diagnostic

import (
	"context"
	"errors"
	"net"
	"strings"
)

// Code returns a bounded label from typed errors, independent of their messages.
func Code(err error) string {
	if err == nil {
		return ""
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline_exceeded"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	}
	var coded interface{ ErrorCode() string }
	if errors.As(err, &coded) {
		if code := strings.TrimSpace(coded.ErrorCode()); validCode(code) {
			return code
		}
	}
	var database interface{ SQLState() string }
	if errors.As(err, &database) {
		if state := strings.ToLower(database.SQLState()); len(state) == 5 && validCode(state) {
			return "postgres_" + state
		}
	}
	var network net.Error
	if errors.As(err, &network) && network.Timeout() {
		return "network_timeout"
	}
	return "operation_failed"
}

func validCode(value string) bool {
	if len(value) == 0 || len(value) > 48 {
		return false
	}
	for _, c := range value {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {
			return false
		}
	}
	return true
}
