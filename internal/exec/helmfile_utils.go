package exec

import (
	"fmt"

	errUtils "github.com/cloudposse/atmos/errors"
	"github.com/cloudposse/atmos/pkg/perf"
	"github.com/cloudposse/atmos/pkg/schema"
)

// checkHelmfileConfig validates the helmfile configuration.
func checkHelmfileConfig(atmosConfig *schema.AtmosConfiguration) error {
	defer perf.Track(atmosConfig, "exec.checkHelmfileConfig")()

	if len(atmosConfig.Components.Helmfile.BasePath) < 1 {
		return fmt.Errorf("%w: must be provided in 'components.helmfile.base_path' config or 'ATMOS_COMPONENTS_HELMFILE_BASE_PATH' ENV variable",
			errUtils.ErrMissingHelmfileBasePath)
	}

	// Note: AWS pattern validation moved to runtime in helmfile.go (ExecuteHelmfile function).
	// This allows use_eks: false to work when set in stack configurations, since validation
	// at this stage only sees global defaults, not stack-level overrides.

	return nil
}
