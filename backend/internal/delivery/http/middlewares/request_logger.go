package middlewares

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}
	return func(c *gin.Context) {
		startedAt := time.Now()
		c.Next()
		attributes := []any{
			"event", "http_request_completed",
			"http_request_id", RequestIDFromContext(c.Request.Context()),
			"method", httpMethod(c.Request.Method),
			"http_route", c.FullPath(),
			"status", c.Writer.Status(),
			"duration_ms", time.Since(startedAt).Milliseconds(),
		}
		if id := generationRequestID(c); id != "" {
			attributes = append(attributes, "generation_request_id", id)
		}
		if code := c.GetString(httpErrorCodeKey); code != "" {
			attributes = append(attributes, "error_code", code)
		}
		logger.InfoContext(c.Request.Context(), "http request completed", attributes...)
	}
}
