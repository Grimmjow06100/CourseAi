package contract

import (
	"context"
	"strings"
)

type principalContextKey struct{}

// Authenticator verifies an access credential and resolves an application identity.
type Authenticator interface {
	Authenticate(ctx context.Context, bearerToken string) (Principal, error)
}

// Principal is the authenticated identity made available to application use cases.
type Principal struct {
	UserID string
}

func (p Principal) Validate() error {
	if strings.TrimSpace(p.UserID) == "" {
		return ErrUnauthenticated
	}
	return nil
}

func ContextWithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, principal)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(Principal)
	return principal, ok && principal.Validate() == nil
}
