package instancestates

import (
	"runtime"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	telemetryapi "github.com/getsphericon/sphericon/gen/telemetry"
	"github.com/getsphericon/sphericon/internal/domain/instance/upgrade"
)

// HostOf is what the Telemetry report says about this process: the version it was built as, the
// edition its License switches on (licensed: an active key, ADR 0035), where it runs and the
// configured locale.
func HostOf(version string, licensed bool) TelemetryHost {
	edition := telemetryapi.TelemetryEditionCore
	if licensed {
		edition = telemetryapi.TelemetryEditionEe
	}
	return TelemetryHost{
		AppVersion:  version,
		Edition:     edition,
		DeployShape: deployShapeOf(upgrade.DetectContainer()),
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		Locale:      telemetryapi.TelemetryLocale(i18n.Instance()),
	}
}

// deployShapeOf maps where upgrade.DetectContainer found the Instance runs to the schema's deploy
// shape.
func deployShapeOf(container upgrade.Container) telemetryapi.TelemetryDeployShape {
	switch container {
	case upgrade.Helm:
		return telemetryapi.TelemetryDeployShapeKubernetes
	case upgrade.Docker:
		return telemetryapi.TelemetryDeployShapeContainer
	case upgrade.BareHost:
		return telemetryapi.TelemetryDeployShapeBinary
	}
	return telemetryapi.TelemetryDeployShapeUnknown
}
