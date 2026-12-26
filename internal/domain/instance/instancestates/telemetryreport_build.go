package instancestates

import (
	"context"
	"slices"
	"time"

	telemetryapi "github.com/getsphericon/sphericon/gen/telemetry"
	"github.com/getsphericon/sphericon/internal/domain/instance/orderofmagnitude"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// schemaVersion is the version of the Telemetry report schema the builder implements
// (typespec/telemetry). A change to the schema bumps it in the same commit.
const schemaVersion = 1

// reportWindow is the look-back of every "in the last 30 days" figure.
const reportWindow = 30 * 24 * time.Hour

// TelemetryHost is what the Telemetry report says about the running binary and its surroundings.
// The builder never reads the process (build info, environment, files): the wiring reads them and
// hands them in (New), so a test builds the same report every time.
type TelemetryHost struct {
	AppVersion  string
	Edition     telemetryapi.TelemetryEdition
	DeployShape telemetryapi.TelemetryDeployShape
	OS          string
	Arch        string
	Locale      telemetryapi.TelemetryLocale
}

// buildReport assembles the Telemetry report (ADR 0032) from the Instance's figures, read from
// core tables only. It is the one builder, the preview and the daily send both call it. Counts
// leave it only as orders of magnitude, so an exact number never does, and it reads nothing that
// names a Workspace or a person.
func (m *Telemetry) buildReport(ctx context.Context, now time.Time) (telemetryapi.TelemetryReport, error) {
	host := m.host
	f, err := m.readFigures(ctx, now)
	if err != nil {
		return telemetryapi.TelemetryReport{}, err
	}
	row := f.State
	sending := make([]telemetryapi.TelemetrySendingChannel, 0, len(f.Channels))
	for _, c := range f.Channels {
		switch c {
		case channels.Email:
			sending = append(sending, telemetryapi.TelemetrySendingChannelEmail)
		case channels.SMS:
			sending = append(sending, telemetryapi.TelemetrySendingChannelSMS)
		case channels.Telegram:
			sending = append(sending, telemetryapi.TelemetrySendingChannelTelegram)
		case channels.WhatsApp:
			sending = append(sending, telemetryapi.TelemetrySendingChannelWhatsapp)
		}
	}
	slices.Sort(sending)

	return telemetryapi.TelemetryReport{
		SchemaVersion:      schemaVersion,
		InstanceID:         row.InstanceID,
		AppVersion:         host.AppVersion,
		Edition:            host.Edition,
		Os:                 host.OS,
		Arch:               host.Arch,
		DeployShape:        host.DeployShape,
		PostgresMajor:      narrow.Int32(f.PostgresMajor),
		Locale:             host.Locale,
		InstanceAgeDays:    max(0, narrow.Int32(now.Sub(row.CreatedAt)/(24*time.Hour))),
		Workspaces:         orderofmagnitude.Of(f.Workspaces),
		Contacts:           orderofmagnitude.Of(f.Contacts),
		EmailsSent30d:      orderofmagnitude.Of(f.Emails.Accepted),
		UsedBroadcasts30d:  f.UsedBroadcasts,
		AutomationsActive:  f.AutomationsActive,
		UsedTracker30d:     f.UsedTracker,
		UsedExternalApi30d: f.UsedExternalAPI,
		WebhooksConfigured: f.WebhooksConfigured,
		SendingChannels:    sending,
	}, nil
}
