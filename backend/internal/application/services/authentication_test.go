package services

import (
	"context"

	"github.com/Grimmjow06100/course-ai/backend/internal/application/contract"
)

func authenticatedTestContext() context.Context {
	return contract.ContextWithPrincipal(context.Background(), contract.Principal{UserID: "user_test"})
}
