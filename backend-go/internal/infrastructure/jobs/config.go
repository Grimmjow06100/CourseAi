package jobs

import appconfig "github.com/Grimmjow06100/course-ai/backend-go/internal/config"

var ErrInvalidWorkerConfig = appconfig.ErrInvalidWorkerConfig

type WorkerConfig = appconfig.WorkerConfig

func DefaultWorkerConfig() WorkerConfig {
	return appconfig.DefaultWorkerConfig()
}
