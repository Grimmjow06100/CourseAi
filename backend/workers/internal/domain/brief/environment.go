package brief

import (
	"fmt"
	"strings"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/textutil"
)

type TechnicalEnvironment struct {
	OperatingSystem   *string              `json:"operatingSystem"`
	Architecture      *string              `json:"architecture"`
	RuntimeVersions   []RuntimeRequirement `json:"runtimeVersions"`
	Tools             []string             `json:"tools"`
	CloudProvider     *string              `json:"cloudProvider"`
	Database          *string              `json:"database"`
	ExecutionMode     *string              `json:"executionMode"`
	CanInstallTools   bool                 `json:"canInstallTools"`
	HasInternetAccess bool                 `json:"hasInternetAccess"`
}

func (e TechnicalEnvironment) Validate() error {
	if len(e.RuntimeVersions) == 0 && len(e.Tools) == 0 && e.OperatingSystem == nil &&
		e.CloudProvider == nil && e.Database == nil && e.ExecutionMode == nil {
		return fmt.Errorf("%w: empty technical environment", ErrInvalidTargetBrief)
	}
	seen := make(map[string]struct{}, len(e.RuntimeVersions))
	for _, runtime := range e.RuntimeVersions {
		name := textutil.CollapseWhitespace(runtime.Name)
		if name == "" {
			return fmt.Errorf("%w: runtime name", ErrInvalidTargetBrief)
		}
		key := strings.ToLower(name)
		if _, exists := seen[key]; exists {
			return fmt.Errorf("%w: duplicate runtime %s", ErrInvalidTargetBrief, name)
		}
		seen[key] = struct{}{}
	}
	return nil
}

type RuntimeRequirement struct {
	Name    string  `json:"name"`
	Version *string `json:"version"`
}
