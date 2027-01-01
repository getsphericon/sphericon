package instancestates

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	telemetryapi "github.com/getsphericon/sphericon/gen/telemetry"
	"github.com/getsphericon/sphericon/internal/domain/instance/stateless/reportschedule"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
)

// reportTimeout bounds one send; there is no retry beyond the next cycle.
const reportTimeout = 5 * time.Second

// NewTelemetryReceiver builds the client that submits the Instance's Telemetry report.
func NewTelemetryReceiver(url string, client *http.Client) (*telemetryapi.Client, error) {
	return telemetryapi.NewClient(url, telemetryapi.WithClient(client))
}

// Telemetry builds the Instance's Telemetry report and sends it when due.
type Telemetry struct {
	ent      *scoped.Unscoped
	env      Environment
	now      func() time.Time
	host     TelemetryHost
	receiver *telemetryapi.Client
	log      *slog.Logger
}

// NewTelemetry builds the preview and sender. A nil receiver allows previews without sending.
func NewTelemetry(unscoped *scoped.Unscoped, env Environment, now func() time.Time, host TelemetryHost, receiver *telemetryapi.Client, log *slog.Logger) *Telemetry {
	if now == nil {
		panic("instancestates: the module needs the Instance clock")
	}
	if log == nil {
		panic("instancestates: the module needs a logger")
	}
	return &Telemetry{ent: unscoped, env: env, now: now, host: host, receiver: receiver, log: log}
}

// TelemetryReport is the Telemetry report as the Instance would send it now, whether or not
// sending is on: the same builder the daily send uses, which a Staff member sees as a preview.
func (m *Telemetry) TelemetryReport(ctx context.Context) (telemetryapi.TelemetryReport, error) {
	return m.buildReport(ctx, m.now())
}

// SendTelemetryReport sends the Telemetry report when every gate lets it through: never in a
// development environment, from a build that is not a release or without a receiver, and
// otherwise only while the effective setting is on, a Staff member acknowledged the notice in
// the Staff console (ADR 0063: an Instance without a Staff member sends nothing) and a report is due.
// A failed send is logged at debug level and left for the next cycle; only a failure to read or
// store the state is an error.
func (m *Telemetry) SendTelemetryReport(ctx context.Context) error {
	if m.receiver == nil || m.env.Dev || !buildinfo.IsRelease(m.host.AppVersion) {
		return nil
	}
	row, err := ensureRow(ctx, m.ent)
	if err != nil {
		return err
	}
	if !Effective(m.env, row.TelemetryEnabled).Enabled || row.NoticeAcknowledgedAt == nil {
		return nil
	}
	now := m.now()
	if !reportschedule.Due(row.InstanceID, *row.NoticeAcknowledgedAt, row.LastReportSentAt, now) {
		return nil
	}
	report, err := m.buildReport(ctx, now)
	if err != nil {
		return err
	}
	sendCtx, cancel := context.WithTimeout(ctx, reportTimeout)
	defer cancel()
	if err := m.receiver.TelemetryReportsSubmit(sendCtx, &report); err != nil {
		m.log.DebugContext(ctx, "telemetry report not sent", "err", err)
		return nil
	}
	return m.ent.InstanceState.UpdateOneID(stateID).SetLastReportSentAt(now).Exec(ctx)
}
