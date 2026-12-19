package bedrock

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Grimmjow06100/course-ai/backend/internal/infrastructure/courseai"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

func TestClassifyBedrockRequestErrors(t *testing.T) {
	t.Parallel()

	const privateMessage = "private request input"
	for _, test := range []struct {
		cause     error
		code      string
		retryable bool
	}{
		{&types.ThrottlingException{Message: aws.String(privateMessage)}, "bedrock_throttled", true},
		{&types.ModelTimeoutException{}, "bedrock_model_timeout", true},
		{&types.ModelNotReadyException{}, "bedrock_model_not_ready", true},
		{&types.ModelErrorException{OriginalStatusCode: aws.Int32(503)}, "bedrock_model_error", true},
		{&types.ModelErrorException{OriginalStatusCode: aws.Int32(400)}, "bedrock_model_error", false},
		{&types.AccessDeniedException{Message: aws.String(privateMessage)}, "bedrock_access_denied", false},
		{&smithy.GenericAPIError{Code: "ExpiredTokenException", Message: privateMessage}, "bedrock_invalid_aws_credentials", false},
		{&types.ValidationException{Message: aws.String(privateMessage)}, "bedrock_validation_error", false},
		{&types.ResourceNotFoundException{}, "bedrock_model_not_found", false},
		{&smithyhttp.RequestSendError{Err: errors.New(privateMessage)}, "bedrock_connection_error", true},
		{&smithyhttp.ResponseError{Response: &smithyhttp.Response{Response: jsonResponse(503, "{}")}, Err: &types.ServiceUnavailableException{}}, "bedrock_http_503", true},
	} {
		cause := &smithy.OperationError{ServiceID: "Bedrock Runtime", OperationName: "Converse", Err: test.cause}
		err := classifyRequestError(cause)
		assertProviderError(t, err, test.code, test.retryable)
		if strings.Contains(err.Error(), privateMessage) {
			t.Errorf("provider diagnostic exposed the original message: %v", err)
		}
	}
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		if err := classifyRequestError(fmt.Errorf("call: %w", cause)); !errors.Is(err, cause) {
			t.Errorf("classifyRequestError() = %v, want %v", err, cause)
		}
	}
}

func TestBedrockRejectsIncompleteOrBlockedResponses(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		reason types.StopReason
		code   string
		retry  bool
	}{
		{types.StopReasonMaxTokens, "invalid_model_output", true},
		{types.StopReasonMalformedModelOutput, "invalid_model_output", true},
		{types.StopReasonEndTurn, "invalid_model_output", true},
		{types.StopReasonContentFiltered, "bedrock_content_blocked", false},
		{types.StopReasonGuardrailIntervened, "bedrock_content_blocked", false},
		{types.StopReasonModelContextWindowExceeded, "bedrock_context_window_exceeded", false},
	} {
		// A truncated or filtered response can still contain text; it must not be used.
		const malformedText = "{private model output"
		response := &bedrockruntime.ConverseOutput{
			StopReason: test.reason,
			Output: &types.ConverseOutputMemberMessage{Value: types.Message{
				Role:    types.ConversationRoleAssistant,
				Content: []types.ContentBlock{&types.ContentBlockMemberText{Value: malformedText}},
			}},
		}
		raw, err := outputJSON(response)
		if len(raw) != 0 {
			t.Fatalf("stop reason %s returned model content", test.reason)
		}
		assertProviderError(t, err, test.code, test.retry)
		if strings.Contains(err.Error(), malformedText) {
			t.Errorf("stop reason %s exposed model text", test.reason)
		}
		if test.retry && !errors.Is(err, courseai.ErrInvalidModelOutput) {
			t.Errorf("stop reason %s error = %v, want invalid model output", test.reason, err)
		}
	}
}

func assertProviderError(t *testing.T, err error, code string, retryable bool) {
	t.Helper()
	var diagnostic interface {
		ErrorCode() string
		Retryable() bool
	}
	if !errors.As(err, &diagnostic) || diagnostic.ErrorCode() != code || diagnostic.Retryable() != retryable {
		t.Fatalf("error = %v, want code %q with retryable=%t", err, code, retryable)
	}
}
