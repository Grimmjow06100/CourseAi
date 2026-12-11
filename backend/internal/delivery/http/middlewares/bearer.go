package middlewares

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
)

func BearerAuthentication(authenticator contract.Authenticator) gin.HandlerFunc {
	duration, err := otel.Meter("courseai.auth").Float64Histogram("courseai.auth.duration", metric.WithUnit("s"))
	if err != nil {
		otel.Handle(err)
	}
	return func(c *gin.Context) {
		start := time.Now()
		ctx, span := otel.Tracer("courseai.auth").Start(c.Request.Context(), "auth.verify")
		result := "rejected"
		finish := func() {
			attribute := attribute.String("courseai.auth.outcome", result)
			span.SetAttributes(attribute)
			span.End()
			duration.Record(ctx, time.Since(start).Seconds(), metric.WithAttributes(attribute))
		}
		authorization := c.Request.Header.Values("Authorization")
		if authenticator == nil || len(authorization) != 1 {
			result = "missing_authorization"
			finish()
			rejectUnauthenticated(c)
			return
		}
		fields := strings.Fields(authorization[0])
		if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
			result = "invalid_authorization"
			finish()
			rejectUnauthenticated(c)
			return
		}

		principal, err := authenticator.Authenticate(ctx, fields[1])
		if errors.Is(err, contract.ErrAuthenticationUnavailable) {
			result = "keys_unavailable"
			span.SetStatus(codes.Error, result)
			finish()
			c.Set(httpErrorCodeKey, "authentication_unavailable")
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"code": "authentication_unavailable", "message": "authentication is temporarily unavailable",
			})
			return
		}
		if err != nil || principal.Validate() != nil {
			finish()
			rejectUnauthenticated(c)
			return
		}
		result = "verified"
		finish()
		c.Request = c.Request.WithContext(contract.ContextWithPrincipal(c.Request.Context(), principal))
		c.Next()
	}
}

func rejectUnauthenticated(c *gin.Context) {
	c.Set(httpErrorCodeKey, "unauthenticated")
	c.Header("WWW-Authenticate", "Bearer")
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"code": "unauthenticated", "message": "authentication is required",
	})
}
