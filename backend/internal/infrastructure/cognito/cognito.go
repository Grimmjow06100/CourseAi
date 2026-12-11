package cognito

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/lestrrat-go/httprc/v3"
	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jws"
	"github.com/lestrrat-go/jwx/v3/jwt"
	"go.opentelemetry.io/otel"
)

const (
	cognitoClockSkew = 15 * time.Second
	maxTokenBytes    = 16 * 1024
)

// Cognito verifies user access tokens against the configured pool's public keys.
type Cognito struct {
	issuer   string
	clientID string
	keys     func(context.Context) (jwk.Set, error)
	clock    jwt.Clock
}

var _ contract.Authenticator = (*Cognito)(nil)

// NewCognito refreshes signing keys for the lifetime of ctx. A cold cache
// leaves protected routes unavailable while the public endpoints can start.
func NewCognito(ctx context.Context, issuer, clientID string) (*Cognito, error) {
	cache, err := jwk.NewCache(ctx, httprc.NewClient())
	if err != nil {
		return nil, fmt.Errorf("start Cognito signing key cache: %w", err)
	}
	keysURL := issuer + "/.well-known/jwks.json"
	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: jwksTransport{
			next:     http.DefaultTransport,
			duration: observability.DurationHistogram(otel.Meter("courseai.cognito"), "courseai.cognito.jwks.duration"),
		},
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	// Refresh on a fixed interval independently of untrusted key IDs.
	if err := cache.Register(ctx, keysURL, jwk.WithWaitReady(false), jwk.WithConstantInterval(time.Minute),
		jwk.WithHTTPClient(client), jwk.WithMaxFetchBodySize(256*1024)); err != nil {
		return nil, fmt.Errorf("register Cognito signing keys: %w", err)
	}
	return &Cognito{
		issuer:   issuer,
		clientID: clientID,
		keys:     func(ctx context.Context) (jwk.Set, error) { return cache.Lookup(ctx, keysURL) },
		clock:    jwt.ClockFunc(time.Now),
	}, nil
}

func (c *Cognito) Authenticate(ctx context.Context, rawToken string) (contract.Principal, error) {
	if len(rawToken) > maxTokenBytes || strings.Count(rawToken, ".") != 2 {
		return contract.Principal{}, contract.ErrUnauthenticated
	}
	message, err := jws.ParseString(rawToken)
	if err != nil || len(message.Signatures()) != 1 {
		return contract.Principal{}, contract.ErrUnauthenticated
	}
	headers := message.Signatures()[0].ProtectedHeaders()
	if headers == nil {
		return contract.Principal{}, contract.ErrUnauthenticated
	}
	algorithm, _ := headers.Algorithm()
	keyID, _ := headers.KeyID()
	if algorithm != jwa.RS256() || keyID == "" {
		return contract.Principal{}, contract.ErrUnauthenticated
	}

	keys, err := c.keys(ctx)
	if err != nil {
		return contract.Principal{}, contract.ErrAuthenticationUnavailable
	}
	key, ok := keys.LookupKeyID(keyID)
	if !ok {
		return contract.Principal{}, contract.ErrUnauthenticated
	}
	token, err := jwt.ParseString(rawToken, jwt.WithKey(jwa.RS256(), key),
		jwt.WithStrictStringClaims(true), jwt.WithIssuer(c.issuer), jwt.WithRequiredClaim(jwt.ExpirationKey),
		jwt.WithRequiredClaim(jwt.IssuedAtKey), jwt.WithClock(c.clock), jwt.WithAcceptableSkew(cognitoClockSkew),
		jwt.WithClaimValue("token_use", "access"), jwt.WithClaimValue("client_id", c.clientID))
	if err != nil {
		return contract.Principal{}, contract.ErrUnauthenticated
	}
	subject, _ := token.Subject()
	if subject == "" || strings.TrimSpace(subject) != subject || subject == c.clientID {
		return contract.Principal{}, contract.ErrUnauthenticated
	}
	// Scope opaque owner IDs to the issuer so independent pools cannot collide.
	digest := sha256.Sum256([]byte(c.issuer + "\x00" + subject))
	return contract.Principal{UserID: hex.EncodeToString(digest[:])}, nil
}
