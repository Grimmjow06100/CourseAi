package clock

import "github.com/Grimmjow06100/course-ai/backend/internal/contract"

var _ contract.Clock = SystemClock{}
