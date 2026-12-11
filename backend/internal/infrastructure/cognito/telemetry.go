package cognito

import (
	"net/http"
	"strconv"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/observability"
	"github.com/Grimmjow06100/course-ai/backend/internal/shared/diagnostic"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

type jwksTransport struct {
	next     http.RoundTripper
	duration metric.Float64Histogram
}

func (t jwksTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	started := time.Now()
	ctx, span := otel.Tracer("courseai.cognito").Start(req.Context(), "cognito.jwks.fetch",
		trace.WithSpanKind(trace.SpanKindClient), trace.WithAttributes(attribute.String("http.request.method", http.MethodGet)))
	defer span.End()
	response, err := t.next.RoundTrip(req.WithContext(ctx))
	code := diagnostic.Code(err)
	if response != nil {
		span.SetAttributes(attribute.Int("http.response.status_code", response.StatusCode))
		if response.StatusCode >= 400 {
			code = "http_" + strconv.Itoa(response.StatusCode)
		}
	}
	observability.MarkError(span, code)
	t.duration.Record(ctx, observability.SecondsSince(started), metric.WithAttributes(attribute.String("error.type", code)))
	return response, err
}
