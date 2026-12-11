package middlewares

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/gin-gonic/gin"
)

type testAuthenticator func(context.Context, string) (contract.Principal, error)

func (f testAuthenticator) Authenticate(ctx context.Context, token string) (contract.Principal, error) {
	return f(ctx, token)
}

func TestBearerAuthentication(t *testing.T) {
	for _, test := range []struct {
		name    string
		headers []string
		want    int
	}{
		{"missing", nil, http.StatusUnauthorized},
		{"wrong scheme", []string{"Basic accepted"}, http.StatusUnauthorized},
		{"multiple values", []string{"Bearer accepted", "Bearer rejected"}, http.StatusUnauthorized},
		{"invalid token", []string{"Bearer rejected"}, http.StatusUnauthorized},
		{"empty principal", []string{"Bearer empty"}, http.StatusUnauthorized},
		{"keys unavailable", []string{"Bearer unavailable"}, http.StatusServiceUnavailable},
		{"valid", []string{"bearer accepted"}, http.StatusNoContent},
	} {
		t.Run(test.name, func(t *testing.T) {
			authenticator := testAuthenticator(func(_ context.Context, token string) (contract.Principal, error) {
				switch token {
				case "accepted":
					return contract.Principal{UserID: "test-owner"}, nil
				case "empty":
					return contract.Principal{}, nil
				case "unavailable":
					return contract.Principal{}, contract.ErrAuthenticationUnavailable
				default:
					return contract.Principal{}, contract.ErrUnauthenticated
				}
			})
			router := gin.New()
			router.Use(BearerAuthentication(authenticator))
			router.GET("/", func(c *gin.Context) {
				principal, ok := contract.PrincipalFromContext(c.Request.Context())
				if !ok || principal.UserID != "test-owner" {
					t.Errorf("unexpected principal: %+v", principal)
				}
				c.Status(http.StatusNoContent)
			})
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			for _, header := range test.headers {
				request.Header.Add("Authorization", header)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != test.want {
				t.Fatalf("status = %d, want %d", response.Code, test.want)
			}
		})
	}
}
