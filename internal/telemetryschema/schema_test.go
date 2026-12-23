package telemetryschema_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	telemetryapi "github.com/getsphericon/sphericon/gen/telemetry"
	"github.com/getsphericon/sphericon/internal/telemetryschema"
)

func sampleReport() telemetryapi.TelemetryReport {
	return telemetryapi.TelemetryReport{
		SchemaVersion:      1,
		InstanceID:         "6f1c1d0e-8a5b-4f43-9a52-2b1f2f6a7c10",
		AppVersion:         "1.4.2",
		Edition:            telemetryapi.TelemetryEditionCore,
		Os:                 "linux",
		Arch:               "arm64",
		DeployShape:        telemetryapi.TelemetryDeployShapeContainer,
		PostgresMajor:      17,
		Locale:             telemetryapi.TelemetryLocaleEn,
		InstanceAgeDays:    42,
		Workspaces:         telemetryapi.OrderOfMagnitude19,
		Contacts:           telemetryapi.OrderOfMagnitude100999,
		EmailsSent30d:      telemetryapi.OrderOfMagnitude10009999,
		UsedBroadcasts30d:  true,
		UsedTracker30d:     true,
		WebhooksConfigured: false,
		SendingChannels:    []telemetryapi.TelemetrySendingChannel{telemetryapi.TelemetrySendingChannelEmail},
	}
}

func marshalFields(t *testing.T, report telemetryapi.TelemetryReport) map[string]any {
	t.Helper()
	body, err := json.Marshal(report)
	require.NoError(t, err)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(body, &fields))
	return fields
}

func validate(t *testing.T, fields map[string]any) error {
	t.Helper()
	body, err := json.Marshal(fields)
	require.NoError(t, err)
	return telemetryschema.Validate(body)
}

func TestSampleReportMatchesPublishedSchema(t *testing.T) {
	body, err := json.Marshal(sampleReport())
	require.NoError(t, err)

	require.NoError(t, telemetryschema.Validate(body))
}

func TestReportWithExactCountIsRejected(t *testing.T) {
	fields := marshalFields(t, sampleReport())
	fields["contacts"] = "137"

	err := validate(t, fields)
	require.ErrorContains(t, err, `Error at "/contacts"`)
}

func TestReportWithUnlistedFieldIsRejected(t *testing.T) {
	fields := marshalFields(t, sampleReport())
	fields["workspaceName"] = "Acme"

	err := validate(t, fields)
	require.ErrorContains(t, err, `property "workspaceName" is unsupported`)
}

func TestReportMissingFieldIsRejected(t *testing.T) {
	fields := marshalFields(t, sampleReport())
	delete(fields, "instanceId")

	err := validate(t, fields)
	require.ErrorContains(t, err, `property "instanceId" is missing`)
}

func TestNonJSONIsRejected(t *testing.T) {
	require.ErrorContains(t, telemetryschema.Validate([]byte("not json")), "telemetry report is not JSON")
}
