package observability

// StartupError exposes the failing startup stage to diagnostic logs.
func StartupError(code string, cause error) error {
	return startupError{code: code, cause: cause}
}

type startupError struct {
	code  string
	cause error
}

func (e startupError) Error() string     { return "backend startup failed (" + e.code + ")" }
func (e startupError) ErrorCode() string { return e.code }
func (e startupError) Unwrap() error     { return e.cause }
