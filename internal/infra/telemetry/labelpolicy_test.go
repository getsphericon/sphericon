package telemetry_test

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/telemetry"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// forbiddenLabel matches label names that identify a tenant or a person (ADR 0018):
// workspace id, contact, email, recipient. Span attributes are out of scope.
var forbiddenLabel = regexp.MustCompile(`(?i)workspace|contact|email|recipient`)

// The metric label policy (ADR 0018) is enforced against the real exposition of the
// metrics listener after real instrumented work ran: jobs worked by the river runtime, a
// domain event's job among them (its envelope carrying a Workspace id and a Contact email).
// Any tenant-bearing label or label value would show up here.
func TestMetricsExpositionCarriesNoTenantLabels(t *testing.T) {
	// The runtimes this test starts are stopped by its cleanups, after t.Context() is done.
	ctx := context.WithoutCancel(t.Context())

	// Global providers must be installed before the instrumented components are built.
	testhelper.InstallOtel(t, func(ctx context.Context) (func(context.Context) error, error) {
		return telemetry.Setup(ctx, &config.Config{OtelServiceName: "sphericon-test"}, "test", buildinfo.Info{})
	})

	srv := telemetry.NewMetricsServer("127.0.0.1:0")
	require.NoError(t, srv.Listen(ctx))
	go func() { cleanup.Served("srv", srv.Serve()) }()
	t.Cleanup(func() { cleanup.Report("shut srv down", srv.Shutdown(context.WithoutCancel(t.Context()))) })

	env := testhelper.Setup(t)
	// Loaded after Setup: it points SPHERICON_DATABASE_URL at this process's database, where river's
	// tables are, and the job runtime below opens its own pool on it.
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	contactEmail := fixtures.ContactAliceEmail

	runJob(t, env, cfg, srv.Addr(), contactEmail)

	code, body := testhelper.HTTPGet(t, "http://"+srv.Addr()+"/metrics")
	require.Equal(t, http.StatusOK, code)

	// Proof that the instrumented paths ran: their metrics are in the exposition.
	require.Contains(t, body, "river_", "job metrics missing")

	parser := expfmt.NewTextParser(model.UTF8Validation)
	families, err := parser.TextToMetricFamilies(strings.NewReader(body))
	require.NoError(t, err)
	require.NotEmpty(t, families)
	for name, family := range families {
		for _, m := range family.GetMetric() {
			for _, label := range m.GetLabel() {
				assert.NotRegexp(t, forbiddenLabel, label.GetName(), "forbidden label name on %s", name)
				for _, secret := range []string{contactEmail} {
					assert.NotContains(t, label.GetValue(), secret, "tenant value in label %s of %s", label.GetName(), name)
				}
			}
		}
	}
}

// runJob runs a real river runtime and waits for a job to be worked.
func runJob(t *testing.T, env *testhelper.TestEnv, cfg *config.Config, srvAddr, contactEmail string) {
	t.Helper()
	// The job client is stopped, and its queues purged, by cleanups that run after t.Context() is done.
	ctx := context.WithoutCancel(t.Context())
	pool, err := db.OpenRiverDB(cfg.DatabaseURL, cfg.DBPool)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(pool, "pool") })
	mod := outboundmessages.New(
		outboundmessages.NewRouting(nil, nil, nil, testhelper.Module[*integrations.Module](env), testhelper.Module[*sendingdomains.Module](env), testhelper.Module[*integrations.Standing](env)),
		outboundmessages.NewLinks(messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](env), testhelper.Module[*integrations.StartLinks](env)),
		outboundmessages.NewClaims(env.Bus, testhelper.Module[*frequencycap.Module](env), testhelper.Module[*providerlimit.Module](env), outboundmessages.Config{}, time.Now),
		testhelper.Module[*outboundmessages.Recipients](env),
		outboundmessages.NewTestDelivery(nil, nil, nil, testhelper.Module[*users.Module](env), time.Now),
		testhelper.Module[*outboundmessages.WorkspacePolicy](env),
	)
	// The runtime's own mail: env.SystemMail works the test's queued Notices before a read, and
	// this queue is the process's committed one.
	mail := &testhelper.CapturingSender{}
	client, err := jobs.NewClient(riverdatabasesql.New(pool), jobs.Deps{
		Ent: env.DB, Bus: env.Bus, Outbound: mod, SystemSender: mail,
		Clock: time.Now, Workspaces: testhelper.Module[*workspaces.Module](env),
		Retention: jobs.Retention{UnverifiedUsers: cfg.UnverifiedUserRetention},
	})
	require.NoError(t, err)
	admin := testhelper.RiverClientOn(t, pool)
	purge := func() {
		_, err := admin.JobDeleteMany(ctx, river.NewJobDeleteManyParams().Queues(river.QueueDefault, broadcasts.Queue, jobkind.QueueWebhooks, events.QueueEvents))
		require.NoError(t, err)
	}
	purge()
	t.Cleanup(purge)
	require.NoError(t, client.Start(ctx))
	t.Cleanup(func() { cleanup.Report("stop the job client", client.Stop(context.WithoutCancel(t.Context()))) })

	inserter, err := jobs.NewInserter(pool)
	require.NoError(t, err)
	_, err = inserter.Insert(ctx, jobs.SendNoticeArgs{EventID: "label-policy", To: contactEmail, Subject: "Policy", Text: "Policy"}, nil)
	require.NoError(t, err)
	require.Eventually(t, func() bool { return len(mail.To(contactEmail)) > 0 }, 10*time.Second, 50*time.Millisecond)
	require.Eventually(t, func() bool { return exposes(t, srvAddr, "river_") }, 10*time.Second, 50*time.Millisecond)

	// A domain event's job, which carries the event's Workspace and Contact address in its args. No enabled
	// endpoint in Acme subscribes to bounces, so the fan-out sends no delivery.
	data, err := json.Marshal(&sendingevents.MessageDelivery{
		Action: systemevent.EmailBounced, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
		Email: contactEmail, BounceKind: systemevent.BounceKindSoft,
	})
	require.NoError(t, err)
	_, err = admin.Insert(ctx, jobs.WebhookEventArgs{
		ID: "01JLABELPOLICY", Name: systemevent.EmailBounced, Version: 1, WorkspaceID: fixtures.AcmeID, Data: data,
	}, nil)
	require.NoError(t, err)
	worked := `kind="` + jobs.WebhookEventArgs{}.Kind() + `"`
	require.Eventually(t, func() bool { return exposes(t, srvAddr, worked) }, 10*time.Second, 50*time.Millisecond, "the event job was worked")
	// The fetch metrics come from otelriver's hook, which only a plugin installs.
	require.Eventually(t, func() bool { return exposes(t, srvAddr, "river_job_get_available") }, 10*time.Second, 50*time.Millisecond)
}

// exposes reports whether the live exposition at addr contains substr.
func exposes(t *testing.T, addr, substr string) bool {
	t.Helper()
	code, body, err := testhelper.TryHTTPGet(t.Context(), "http://"+addr+"/metrics")
	return err == nil && code == http.StatusOK && strings.Contains(body, substr)
}
