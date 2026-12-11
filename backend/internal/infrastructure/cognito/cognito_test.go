package cognito

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jws"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

func TestCognitoAccessToken(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	publicKey, err := jwk.Import(&privateKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := publicKey.Set(jwk.KeyIDKey, "signing-key"); err != nil {
		t.Fatal(err)
	}
	keys := jwk.NewSet()
	if err := keys.AddKey(publicKey); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	verifier := Cognito{
		issuer: "https://issuer.example/pool", clientID: "spa-client",
		keys:  func(context.Context) (jwk.Set, error) { return keys, nil },
		clock: jwt.ClockFunc(func() time.Time { return now }),
	}
	issue := func(t *testing.T, subject, kid, claim string, value any) string {
		t.Helper()
		claims := map[string]any{
			"sub": subject, "iss": verifier.issuer, "client_id": verifier.clientID,
			"token_use": "access", "iat": now.Add(-time.Minute), "exp": now.Add(time.Minute),
		}
		if claim != "" {
			if value == nil {
				delete(claims, claim)
			} else {
				claims[claim] = value
			}
		}
		token := jwt.New()
		for key, value := range claims {
			if err := token.Set(key, value); err != nil {
				t.Fatal(err)
			}
		}
		headers := jws.NewHeaders()
		if kid != "" {
			if err := headers.Set(jws.KeyIDKey, kid); err != nil {
				t.Fatal(err)
			}
		}
		signed, err := jwt.Sign(token, jwt.WithKey(jwa.RS256(), privateKey, jws.WithProtectedHeaders(headers)))
		if err != nil {
			t.Fatal(err)
		}
		return string(signed)
	}
	for _, test := range []struct {
		name, subject, kid, claim string
		value                     any
	}{
		{"ID token", "person", "signing-key", "token_use", "id"},
		{"wrong app client", "person", "signing-key", "client_id", "another-app"},
		{"wrong issuer", "person", "signing-key", "iss", "https://other.example/pool"},
		{"expired", "person", "signing-key", "exp", now.Add(-time.Minute)},
		{"missing expiration", "person", "signing-key", "exp", nil},
		{"future issue time", "person", "signing-key", "iat", now.Add(time.Minute)},
		{"future not-before", "person", "signing-key", "nbf", now.Add(time.Minute)},
		{"missing subject", "", "signing-key", "sub", nil},
		{"application subject", "spa-client", "signing-key", "", nil},
		{"unknown key", "person", "unknown", "", nil},
		{"missing key identifier", "person", "", "", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := verifier.Authenticate(t.Context(), issue(t, test.subject, test.kid, test.claim, test.value))
			if !errors.Is(err, contract.ErrUnauthenticated) {
				t.Fatalf("authentication error = %v", err)
			}
		})
	}
	first := issue(t, "person", "signing-key", "", nil)
	second := issue(t, "other-person", "signing-key", "", nil)
	parts := strings.Split(first, ".")
	replacement := "A"
	if strings.HasPrefix(parts[2], replacement) {
		replacement = "B"
	}
	parts[2] = replacement + parts[2][1:]
	if _, err := verifier.Authenticate(t.Context(), strings.Join(parts, ".")); !errors.Is(err, contract.ErrUnauthenticated) {
		t.Fatalf("invalid signature error = %v", err)
	}
	a, err := verifier.Authenticate(t.Context(), first)
	if err != nil || len(a.UserID) != 64 {
		t.Fatalf("first owner = %+v, %v", a, err)
	}
	b, err := verifier.Authenticate(t.Context(), second)
	if err != nil || b.UserID == a.UserID {
		t.Fatalf("second owner = %+v, %v", b, err)
	}
	again, err := verifier.Authenticate(t.Context(), issue(t, "person", "signing-key", "iat", now))
	if err != nil || again != a {
		t.Fatalf("renewed identity = %+v, %v", again, err)
	}
	verifier.keys = func(context.Context) (jwk.Set, error) { return nil, errors.New("test key provider unavailable") }
	if _, err := verifier.Authenticate(t.Context(), first); !errors.Is(err, contract.ErrAuthenticationUnavailable) {
		t.Fatalf("unavailable keys error = %v", err)
	}
}
