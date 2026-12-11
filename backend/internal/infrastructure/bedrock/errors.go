package bedrock

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

type providerError struct {
	code      string
	retryable bool
}

func (e providerError) Error() string     { return "Bedrock request failed: " + e.code }
func (e providerError) ErrorCode() string { return e.code }
func (e providerError) Retryable() bool   { return e.retryable }

// Never pass AWS error bodies to worker logs or persisted job diagnostics.
func classifyRequestError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	}
	var apiError smithy.APIError
	if errors.As(err, &apiError) {
		switch apiError.ErrorCode() {
		case "ThrottlingException":
			return providerError{code: "bedrock_throttled", retryable: true}
		case "ModelTimeoutException":
			return providerError{code: "bedrock_model_timeout", retryable: true}
		case "ModelNotReadyException":
			return providerError{code: "bedrock_model_not_ready", retryable: true}
		case "AccessDeniedException":
			return providerError{code: "bedrock_access_denied"}
		case "ExpiredTokenException", "ExpiredToken", "UnrecognizedClientException", "InvalidSignatureException":
			return providerError{code: "bedrock_invalid_aws_credentials"}
		case "ResourceNotFoundException":
			return providerError{code: "bedrock_model_not_found"}
		case "ValidationException":
			return providerError{code: "bedrock_validation_error"}
		}
	}
	var modelError *types.ModelErrorException
	if errors.As(err, &modelError) {
		return providerError{code: "bedrock_model_error", retryable: retryableHTTPStatus(int(aws.ToInt32(modelError.OriginalStatusCode)))}
	}
	var responseError interface{ HTTPStatusCode() int }
	if errors.As(err, &responseError) {
		status := responseError.HTTPStatusCode()
		return providerError{code: "bedrock_http_" + strconv.Itoa(status), retryable: retryableHTTPStatus(status)}
	}
	var sendError *smithyhttp.RequestSendError
	if errors.As(err, &sendError) {
		return providerError{code: "bedrock_connection_error", retryable: true}
	}
	return providerError{code: "bedrock_request_error"}
}

func retryableHTTPStatus(status int) bool {
	return status == http.StatusRequestTimeout || status == http.StatusTooManyRequests || status >= http.StatusInternalServerError
}
