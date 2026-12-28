package instancestates_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	telemetryapi "github.com/getsphericon/sphericon/gen/telemetry"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/instance/stateless/reportschedule"
	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/telemetryschema"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// receiver is a fake telemetry receiver: it keeps every body it was sent, and the time on now
// (the rig's clock, when set) each one arrived at.
type receiver struct {
	*httptest.Server

	mu     sync.Mutex
	now    func() time.Time
	bodies [][]byte
	at     []time.Time
}

func newReceiver(t *testing.T, status int, observe ...func(*http.Request)) *receiver {
	t.Helper()
	r := &receiver{}
	r.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		for _, callback := range observe {
			callback(req)
		}
		body, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		r.mu.Lock()
		r.bodies = append(r.bodies, body)
		if r.now != nil {
			r.at = append(r.at, r.now())
		}
		r.mu.Unlock()
		w.WriteHeader(status)
	}))
	t.Cleanup(r.Close)
	return r
}

func (r *receiver) got() [][]byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([][]byte(nil), r.bodies...)
}

// sentAt is when each report arrived, on the rig's clock, in order.
func (r *receiver) sentAt() []time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]time.Time(nil), r.at...)
}

type rig struct {
	mod         *instancestates.Telemetry
	settings    *instancestates.Settings
	environment instancestates.Environment
	recv        *receiver
	clock       *testhelper.Clock
	db          *ent.Client
	host        instancestates.TelemetryHost
}

// newRig builds an Instance state module and a Telemetry report that would send: a production-like config (not dev) over
// the receiver, a release version and the notice acknowledged at the clock's time. edit
// changes the config, version is the running version.
// noPrep is the preparation of a case that needs none.
func noPrep(*testing.T, *rig) {}

func newRig(t *testing.T, version string, edit func(*config.Config), observe ...func(*http.Request)) *rig {
	t.Helper()
	r := newUnacknowledgedRig(t, version, edit, observe...)
	// test writes: the Instance state is one row, which the fixtures hold with the notice unacknowledged (newUnacknowledgedRig's tests); every caller of newRig needs it acknowledged to send, so this is the move into that state, kept
	require.NoError(t, r.settings.AcknowledgeNotice(t.Context()))
	return r
}

// newUnacknowledgedRig is a rig on the Instance as the fixtures hold it: its notice is not acknowledged.
func newUnacknowledgedRig(t *testing.T, version string, edit func(*config.Config), observe ...func(*http.Request)) *rig {
	t.Helper()
	env := testhelper.Setup(t)
	recv := newReceiver(t, http.StatusNoContent, observe...)
	cfg := &config.Config{}
	if edit != nil {
		edit(cfg)
	}
	clk := testhelper.NewClock(time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC))
	recv.now = clk.Now
	host := testHost
	host.AppVersion = version
	client, err := instancestates.NewTelemetryReceiver(recv.URL, httptelemetry.New())
	require.NoError(t, err)
	environment := instancestates.EnvironmentOf(cfg, buildinfo.Info{Version: version}, time.Time{}, nil)
	mod := instancestates.NewTelemetry(env.Unscoped, environment, clk.Now, host, client, slog.Default())
	settings := instancestates.NewSettings(env.Unscoped, environment, clk.Now, nil, nil, nil)
	return &rig{mod: mod, settings: settings, environment: environment, recv: recv, clock: clk, db: env.DB, host: host}
}

func (r *rig) lastSent(t *testing.T) *time.Time {
	t.Helper()
	row := r.db.InstanceState.Query().OnlyX(t.Context())
	return row.LastReportSentAt
}

// offset is the Instance's fixed time of day for its report.
func (r *rig) offset(t *testing.T) time.Duration {
	t.Helper()
	row := r.db.InstanceState.Query().OnlyX(t.Context())
	return reportschedule.Offset(row.InstanceID)
}

// firstSend moves the clock to the moment the first report is due.
func (r *rig) firstSend(t *testing.T) {
	t.Helper()
	r.clock.Advance(r.offset(t))
}

func TestSenderPostsTheReportThePreviewShowsAndRecordsWhenItWasSent(t *testing.T) {
	recorder := testhelper.RecordSpans(t)
	ctx, parent := testhelper.TracedParent(t, "submit Telemetry report")
	received := make(chan trace.SpanContext, 1)
	r := newRig(t, "1.4.2", nil, func(req *http.Request) {
		received <- testhelper.RemoteSpan(req)
	})
	r.firstSend(t)
	preview, err := r.mod.TelemetryReport(t.Context())
	require.NoError(t, err)
	want, err := json.Marshal(preview)
	require.NoError(t, err)

	err = r.mod.SendTelemetryReport(ctx)
	require.NoError(t, err)

	sentAt := r.recv.sentAt()
	require.Equal(t, []time.Time{r.clock.Now()}, sentAt)
	bodies := r.recv.got()
	require.NoError(t, telemetryschema.Validate(bodies[0]))
	assert.JSONEq(t, string(want), string(bodies[0]))
	sent := r.lastSent(t)
	require.NotNil(t, sent)
	assert.True(t, sent.Equal(r.clock.Now()))

	remote := testhelper.Receive(t, received, "the Telemetry receiver received the report")
	transport := testhelper.SpanByRemote(t, recorder, remote)
	assert.Equal(t, trace.SpanKindClient, transport.SpanKind())
	operation, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.SpanContext().Equal(transport.Parent())
	})
	require.True(t, ok, "the outgoing request span belongs to the generated operation")
	assert.Equal(t, telemetryapi.TelemetryReportsSubmitOperation, operation.Name())
	assert.Equal(t, parent.SpanContext(), operation.Parent())
}

func TestSenderSendsOncePerDay(t *testing.T) {
	r := newRig(t, "1.4.2", nil)
	r.firstSend(t)
	first := r.clock.Now()
	require.NoError(t, r.mod.SendTelemetryReport(t.Context()))

	r.clock.Advance(3 * time.Hour)
	require.NoError(t, r.mod.SendTelemetryReport(t.Context()))
	sentAt := r.recv.sentAt()
	assert.Equal(t, []time.Time{first}, sentAt)

	r.clock.Advance(24 * time.Hour)
	require.NoError(t, r.mod.SendTelemetryReport(t.Context()))
	sentAt = r.recv.sentAt()
	assert.Equal(t, []time.Time{first, r.clock.Now()}, sentAt)
	sent := r.lastSent(t)
	assert.True(t, sent.Equal(r.clock.Now()))
}

func TestSenderFirstReportWaitsTheOffsetAfterTheNoticeAndLaterOnesKeepTheTimeOfDay(t *testing.T) {
	r := newRig(t, "1.4.2", nil)
	acked := r.clock.Now()
	offset := r.offset(t)

	r.clock.Set(acked.Add(offset - time.Nanosecond))
	require.NoError(t, r.mod.SendTelemetryReport(t.Context()))
	assert.Empty(t, r.recv.got())

	first := acked.Add(offset)
	r.clock.Set(first)
	require.NoError(t, r.mod.SendTelemetryReport(t.Context()))
	sentAt := r.recv.sentAt()
	assert.Equal(t, []time.Time{first}, sentAt)

	nextSlot := r.clock.Now().Truncate(24 * time.Hour).Add(24*time.Hour + offset)
	r.clock.Set(nextSlot.Add(-time.Minute))
	require.NoError(t, r.mod.SendTelemetryReport(t.Context()))
	sentAt = r.recv.sentAt()
	assert.Equal(t, []time.Time{first}, sentAt)

	r.clock.Set(nextSlot)
	require.NoError(t, r.mod.SendTelemetryReport(t.Context()))
	sentAt = r.recv.sentAt()
	assert.Equal(t, []time.Time{first, nextSlot}, sentAt)
}

func TestSenderStaysSilent(t *testing.T) {
	yes, no := true, false
	for name, c := range map[string]struct {
		version string
		edit    func(*config.Config)
		prep    func(*testing.T, *rig)
	}{
		"environment off":                   {"1.4.2", func(c *config.Config) { c.Telemetry = &no }, noPrep},
		"do not track":                      {"1.4.2", func(c *config.Config) { c.DoNotTrack = true }, noPrep},
		"do not track beats environment on": {"1.4.2", func(c *config.Config) { c.Telemetry = &yes; c.DoNotTrack = true }, noPrep},
		"switched off in the app": {"1.4.2", nil, func(t *testing.T, r *rig) {
			t.Helper()
			err := r.settings.SetTelemetry(t.Context(), false)
			require.NoError(t, err)
		}},
		"development environment": {"1.4.2", func(c *config.Config) { c.IsDev = true }, noPrep},
		"dev build":               {"dev", nil, noPrep},
		"prerelease build":        {"1.5.0-rc.1", nil, noPrep},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, c.version, c.edit)
			r.firstSend(t)
			c.prep(t, r)

			require.NoError(t, r.mod.SendTelemetryReport(t.Context()))

			assert.Empty(t, r.recv.got())
			sent := r.lastSent(t)
			assert.Nil(t, sent)
		})
	}
}

// The Instance the fixtures hold has not acknowledged the telemetry notice: it sends nothing.
func TestSenderStaysSilentWhileTheNoticeIsNotAcknowledged(t *testing.T) {
	r := newUnacknowledgedRig(t, "1.4.2", nil)
	r.firstSend(t)

	require.NoError(t, r.mod.SendTelemetryReport(t.Context()))

	assert.Empty(t, r.recv.got())
	sent := r.lastSent(t)
	assert.Nil(t, sent)
}

func TestSenderSendsWhenTheEnvironmentTurnsItOnWithoutTheStaffMembersChoice(t *testing.T) {
	yes := true
	r := newRig(t, "1.4.2", func(c *config.Config) { c.Telemetry = &yes })
	r.firstSend(t)

	require.NoError(t, r.mod.SendTelemetryReport(t.Context()))

	sentAt := r.recv.sentAt()
	assert.Equal(t, []time.Time{r.clock.Now()}, sentAt)
}

func TestSenderLeavesThingsHealthyWhenTheReceiverIsUnreachableOrRefuses(t *testing.T) {
	r := newRig(t, "1.4.2", nil)
	r.firstSend(t)
	r.recv.Close()

	require.NoError(t, r.mod.SendTelemetryReport(t.Context()))
	sent := r.lastSent(t)
	assert.Nil(t, sent)

	failing := newReceiver(t, http.StatusInternalServerError)
	client, err := instancestates.NewTelemetryReceiver(failing.URL, httptelemetry.New())
	require.NoError(t, err)
	sender := instancestates.NewTelemetry(testhelper.UnscopedOf(r.db), r.environment, r.clock.Now, r.host, client, slog.Default())

	require.NoError(t, sender.SendTelemetryReport(t.Context()))
	sent = r.lastSent(t)
	assert.Nil(t, sent)
}
