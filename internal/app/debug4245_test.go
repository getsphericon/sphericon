package app_test

// [DEBUG-4245] The measuring harness of issue #4245, rebuilt from "Measured" of ADR 0409: the whole app
// in one process over a database of the test's own, a fake email Provider, DEBUG4245_ACCOUNTS accounts
// limited to DEBUG4245_LIMIT a second, each with an Automation of one email Step that
// DEBUG4245_CONTACTS Contacts enter at once. Never commit it.
//
//	DEBUG4245=1 mise run test -- ./internal/app -run TestDebug4245 -count=1 -v -timeout 10m
//
// Variants, one variable each: DEBUG4245_POLL=500ms (how often automation_sends is polled),
// DEBUG4245_COOLDOWN=20ms (the least time between two fetches of automation_sends, river's is 100 ms),
// DEBUG4245_SNOOZE=1 (a deferred send snoozes its job in place of queueing a new one),
// DEBUG4245_TURN=1 (a deferred send waits for its turn at 1 a second), DEBUG4245_ORDER=accounts, mixed or
// natural (how the sends of the accounts stand in the queue when it opens).

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/riverqueue/river"
	"github.com/samber/do/v2"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type debugMail struct {
	*integrationstest.Email

	answer time.Duration
	mu     sync.Mutex
	calls  []debugCall
}

type debugCall struct {
	from string
	at   time.Time
}

func (p *debugMail) Provider() providerexec.Provider {
	provider := p.Email.Provider()
	provider.Email = p
	return provider
}

func (p *debugMail) SendEmail(_ context.Context, req *v1.SendEmailRequest) (*v1.SendEmailResponse, error) {
	p.mu.Lock()
	p.calls = append(p.calls, debugCall{from: req.GetEnvelopeFrom() + req.GetSettings()["mailbox"] + req.GetCredentials()["key"], at: time.Now()})
	p.mu.Unlock()
	time.Sleep(p.answer)
	return &v1.SendEmailResponse{Outcome: v1.SendOutcome_SEND_OUTCOME_ACCEPTED, MessageId: req.GetEnvelopeTo()[0]}, nil
}

func debugInt(t *testing.T, name string, or int) int {
	t.Helper()
	v := os.Getenv(name)
	if v == "" {
		return or
	}
	n, err := strconv.Atoi(v)
	require.NoError(t, err)
	return n
}

func debugLoad() string {
	out, _ := exec.Command("uptime").Output()
	_, load, _ := strings.Cut(string(out), "load averages: ")
	return strings.TrimSpace(load)
}

// debugSample is the queue of the sends at one moment.
type debugSample struct {
	at time.Time
	// hidden are the jobs due that river has not made available, ready the ones available and due, early
	// the available ones not due yet, asleep the scheduled ones not due yet.
	hidden, ready, early, asleep, running int
}

func quantile(d []time.Duration, q float64) time.Duration {
	if len(d) == 0 {
		return 0
	}
	slices.Sort(d)
	return d[min(int(q*float64(len(d))), len(d)-1)].Round(time.Millisecond)
}

func TestDebug4245(t *testing.T) {
	if os.Getenv("DEBUG4245") == "" {
		t.Skip("a measurement of issue #4245, run by hand")
	}
	const providerID = "debug-4245-mail"
	const senderSchema = `{"type":"object","required":["mailbox"],"x-identity":["mailbox"],"x-sender-name":"byline","properties":{"mailbox":{"type":"string"},"byline":{"type":"string"}}}`
	ctx := t.Context()
	accounts, people, limit := debugInt(t, "DEBUG4245_ACCOUNTS", 8), debugInt(t, "DEBUG4245_CONTACTS", 60), debugInt(t, "DEBUG4245_LIMIT", 1)
	window := time.Duration(debugInt(t, "DEBUG4245_SECONDS", 45)) * time.Second
	mail := &debugMail{Email: integrationstest.NewEmail(providerID, senderSchema, false), answer: time.Duration(debugInt(t, "DEBUG4245_ANSWER_MS", 20)) * time.Millisecond}

	url := testhelper.RealDBURL(t)
	env := testhelper.Setup(t, testhelper.CommittedOn(url), testhelper.WithEmbeddedProvider(mail.Provider()), testhelper.WorkspaceMailThroughExecutor())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeContactsWrite))
	collector := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AcmeID, apitokens.ScopeEventsWrite))
	emailOf := func(account, person int) string { return fmt.Sprintf("debug-%d-%d@example.com", account, person) }
	accountOf := map[int64]int{}
	for i := range accounts {
		mailbox := fmt.Sprintf("news%d@mail.acme.com", i)
		account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
			ProviderID: providerID, Name: siteapi.Name(mailbox), Authorization: siteapi.ConnectionSettings{"key": "key-" + strconv.Itoa(i)},
			Sender: siteapi.NewOptFirstSenderInput(siteapi.FirstSenderInput{Config: siteapi.FirstSenderConfigInput{OneOf: siteapi.NewFirstSenderGenericConfigFirstSenderConfigInputSum(
				siteapi.FirstSenderGenericConfig{Kind: siteapi.FirstSenderGenericConfigKindGeneric, ProviderID: providerID, Channel: siteapi.IntegrationChannelEmail,
					Values: siteapi.SiteSenderValues{"mailbox": mailbox, "byline": "News"}})}}),
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: ws})
		require.NoError(t, err)
		env.Unscoped.Connection.UpdateOneID(testhelper.Key(account.ID)).SetMaxPerSecond(limit).ExecX(ctx)
		rows, err := owner.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceID: ws})
		require.NoError(t, err)
		sender, ok := lo.Find(rows, func(r siteapi.SiteIntegrationResource) bool {
			cfg, generic := r.Config.OneOf.GetSiteGenericConfig()
			return generic && cfg.ConnectionID.Or("") == account.ID
		})
		require.True(t, ok)
		created, err := owner.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
			PublicName: siteapi.NewOptName("Debug updates"), Name: siteapi.Name(fmt.Sprintf("Debug %d", i)), Trigger: testhelper.SiteTrigger(fmt.Sprintf("debug_go_%d", i)),
			Steps: testhelper.SitePathEdit(siteapi.EmailStepInput{
				Type: siteapi.EmailStepInputTypeEmail, Subject: "Hello", IntegrationID: siteapi.NewOptNilEntityID(sender.ID),
				Doc: siteapi.NewOptNilEmailBlockArray(testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Hello")),
			}),
		}, siteapi.SiteAutomationsCreateParams{WorkspaceID: ws})
		require.NoError(t, err)
		id := testhelper.Key(created.ID)
		_, err = owner.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, id))},
			siteapi.SiteAutomationsPublishParams{WorkspaceID: ws, AutomationID: created.ID})
		require.NoError(t, err)
		accountOf[id] = i
		in := &externalapi.UpsertContactsInput{}
		for p := range people {
			in.Contacts = append(in.Contacts, externalapi.UpsertContactInput{
				SubjectID: externalapi.NewOptNilString("shopper-" + emailOf(i, p)), Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(emailOf(i, p))),
			})
		}
		_, err = shop.ContactsBatchUpsert(ctx, in, externalapi.ContactsBatchUpsertParams{})
		require.NoError(t, err)
	}

	var mu sync.Mutex
	var sends []automations.Debug4245Send
	due := map[int64]time.Time{}
	var late []time.Duration
	automations.Debug4245OnSend = func(s automations.Debug4245Send) {
		mu.Lock()
		defer mu.Unlock()
		if at, ok := due[s.RunID]; ok {
			late = append(late, s.Began.Sub(at))
			delete(due, s.RunID)
		}
		sends = append(sends, s)
	}
	automations.Debug4245OnDefer = func(runID int64, at time.Time) {
		mu.Lock()
		defer mu.Unlock()
		due[runID] = at
	}

	t.Setenv("SPHERICON_DATABASE_URL", url)
	t.Setenv("SPHERICON_METRICS_ADDR", "")
	t.Setenv("SPHERICON_APP_URL", "http://localhost:3000")
	var container do.Injector
	a, err := app.New("test", app.WithListener(listen(t)), app.WithEdition(func(i do.Injector) {
		container = i
		do.OverrideValue(i, app.EmbeddedProviders(func(r *providerexec.Registry) providerexec.Executor {
			require.NoError(t, r.Register(mail.Provider()))
			return r
		}))
	}))
	require.NoError(t, err)
	require.NoError(t, a.Start(context.WithoutCancel(ctx)))
	t.Cleanup(func() { cleanup.Report("close the app", a.Close(closeCtx(t))) })
	time.Sleep(time.Duration(debugInt(t, "DEBUG4245_WARM", 12)) * time.Second)

	before := debugLoad()
	// The queue of the sends stands until every Contact is enrolled, so the backlog is there at once.
	queue := do.MustInvoke[*river.Client[*sql.Tx]](container)
	require.NoError(t, queue.QueuePause(ctx, automations.QueueSends, nil))
	time.Sleep(time.Second)
	var enroll sync.WaitGroup
	for i := range accounts {
		enroll.Go(func() {
			in := &externalapi.RecordEventsInput{}
			for p := range people {
				in.Events = append(in.Events, externalapi.EventInput{
					SubjectID: externalapi.NewOptNilString("shopper-" + emailOf(i, p)), Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(emailOf(i, p))), Action: fmt.Sprintf("debug_go_%d", i),
				})
			}
			if err := testhelper.RecordEvents(ctx, collector, in); err != nil {
				t.Error(err)
			}
		})
	}
	enroll.Wait()
	watch, err := sql.Open("pgx", url)
	require.NoError(t, err)
	watch.SetMaxOpenConns(1)
	t.Cleanup(func() { cleanup.Close(watch, "the watching connection") })
	require.Eventually(t, func() bool {
		var n int
		err := watch.QueryRowContext(ctx, `SELECT count(DISTINCT args->>'run_id') FROM river_job WHERE kind = 'automation_run_step' AND queue = 'automation_sends'`).Scan(&n)
		return err == nil && n >= accounts*people
	}, time.Minute, 50*time.Millisecond, "every Contact is enrolled")

	order := os.Getenv("DEBUG4245_ORDER")
	switch order {
	case "", "accounts": // each account's sends stand together, as Automations that enroll one after another leave them
		order = "accounts"
		_, err = watch.ExecContext(ctx, `UPDATE river_job j SET scheduled_at = now() - interval '1 minute' + r.place * interval '1 ms'
			FROM (SELECT id, row_number() OVER (ORDER BY automation_id, id) AS place FROM automation_runs) r
			WHERE j.kind = 'automation_run_step' AND j.queue = 'automation_sends' AND r.id = (j.args->>'run_id')::bigint`)
		require.NoError(t, err)
	case "mixed": // one of each account in turn
		_, err = watch.ExecContext(ctx, `UPDATE river_job j SET scheduled_at = now() - interval '1 minute' + r.place * interval '1 ms'
			FROM (SELECT id, row_number() OVER (ORDER BY nth, automation_id) AS place FROM
				(SELECT id, automation_id, row_number() OVER (PARTITION BY automation_id ORDER BY id) AS nth FROM automation_runs) x) r
			WHERE j.kind = 'automation_run_step' AND j.queue = 'automation_sends' AND r.id = (j.args->>'run_id')::bigint`)
		require.NoError(t, err)
	case "natural":
	}
	require.Zero(t, automations.Debug4245Runs.Load(), "no send ran before the backlog stood")
	require.NoError(t, queue.QueueResume(ctx, automations.QueueSends, nil))
	start := time.Now()
	runsAtStart := automations.Debug4245Runs.Load()
	var samples []debugSample
	for time.Since(start) < window {
		s := debugSample{at: time.Now()}
		err := watch.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE state = 'scheduled' AND scheduled_at <= now()), count(*) FILTER (WHERE state = 'available' AND scheduled_at <= now()),
			count(*) FILTER (WHERE state = 'available' AND scheduled_at > now()), count(*) FILTER (WHERE state = 'scheduled' AND scheduled_at > now()), count(*) FILTER (WHERE state = 'running')
			FROM river_job WHERE queue = 'automation_sends' AND state IN ('scheduled', 'available', 'running')`).Scan(&s.hidden, &s.ready, &s.early, &s.asleep, &s.running)
		require.NoError(t, err)
		samples = append(samples, s)
		time.Sleep(100 * time.Millisecond)
	}
	end := time.Now()
	runs := automations.Debug4245Runs.Load() - runsAtStart
	after := debugLoad()

	mu.Lock()
	ended := slices.Clone(sends)
	lateness := slices.Clone(late)
	mu.Unlock()
	mail.mu.Lock()
	calls := slices.Clone(mail.calls)
	mail.mu.Unlock()
	within := func(at time.Time) bool { return !at.Before(start) && at.Before(end) }
	took := end.Sub(start).Seconds()
	// The wall clock runs on while the machine sleeps, the monotonic one does not.
	if slept := end.Round(0).Sub(start.Round(0)) - end.Sub(start); slept > time.Second || slept < -time.Second {
		t.Fatalf("RESULT VOID: the machine slept for %s during the measurement", slept)
	}

	endings, spent := map[string]int{}, map[string]time.Duration{}
	var waits []time.Duration
	var busy time.Duration
	begun := 0
	for _, s := range ended {
		if !within(s.Began) {
			continue
		}
		begun++
		name := string(s.Result.Outcome)
		if s.Result.Outcome == outboundmessages.Deferral {
			name += "/" + string(s.Result.Cause)
			if s.Result.NoPlace {
				name += "/no place"
			}
			waits = append(waits, s.Result.Wait)
		}
		if s.Err != nil {
			name = "error: " + s.Err.Error()
		}
		endings[name]++
		spent[name] += s.Ended.Sub(s.Began)
		busy += s.Ended.Sub(s.Began)
	}
	perAccount := map[string]int{}
	inWindow := 0
	seconds := int(took) + 1
	sentIn, ranIn := make([]int, seconds), make([]int, seconds)
	for _, c := range calls {
		if within(c.at) {
			inWindow++
			perAccount[c.from]++
			sentIn[int(c.at.Sub(start).Seconds())]++
		}
	}
	for _, s := range ended {
		if within(s.Began) {
			ranIn[int(s.Began.Sub(start).Seconds())]++
		}
	}

	t.Logf("RESULT order=%s", order)
	var starts []time.Time
	for _, e := range ended {
		if within(e.Began) {
			starts = append(starts, e.Began)
		}
	}
	slices.SortFunc(starts, time.Time.Compare)
	var gaps []time.Duration // between the first runs of two batches: runs that start within 15 ms are one
	var sizes []time.Duration
	batch, size := time.Time{}, 0
	for i, at := range starts {
		if i == 0 || at.Sub(starts[i-1]) > 15*time.Millisecond {
			if size > 0 {
				gaps, sizes = append(gaps, at.Sub(batch)), append(sizes, time.Duration(size)*time.Second)
			}
			batch, size = at, 0
		}
		size++
	}
	t.Logf("RESULT runs start in batches: %d, apart median %s, of median %.0f and at most %.0f runs", len(gaps), quantile(gaps, 0.5), quantile(sizes, 0.5).Seconds(), quantile(sizes, 1).Seconds())
	t.Logf("RESULT cooldown=%q", os.Getenv("DEBUG4245_COOLDOWN"))
	t.Logf("RESULT variant poll=%q snooze=%q turn=%q accounts=%d people=%d limit=%d answer=%s", os.Getenv("DEBUG4245_POLL"), os.Getenv("DEBUG4245_SNOOZE"), os.Getenv("DEBUG4245_TURN"), accounts, people, limit, mail.answer)
	t.Logf("RESULT load before %s, after %s", before, after)
	t.Logf("RESULT %.1f s: %d runs, %d of them asked to send, %d messages, %.2f runs a message, %.3f sends a second an account", took, runs, begun, inWindow,
		float64(runs)/float64(inWindow), float64(inWindow)/took/float64(accounts))
	for _, name := range slices.Sorted(maps4245(endings)) {
		t.Logf("RESULT ending %-40s %5d, mean %s", name, endings[name], (spent[name] / time.Duration(endings[name])).Round(time.Millisecond))
	}
	t.Logf("RESULT workers busy %.2f of 8 (by run times), %.2f (by samples); asked wait min/median/max %s %s %s", busy.Seconds()/took,
		lo.MeanBy(samples, func(s debugSample) float64 { return float64(s.running) }), quantile(waits, 0), quantile(waits, 0.5), quantile(waits, 1))
	t.Logf("RESULT a deferred send ran after it was due: 10%% %s, median %s, 90%% %s, max %s (%d)", quantile(lateness, 0.1), quantile(lateness, 0.5), quantile(lateness, 0.9), quantile(lateness, 1), len(lateness))
	idle := lo.Filter(samples, func(s debugSample, _ int) bool { return s.running < 8 })
	share := func(match func(debugSample) bool) float64 { return 100 * float64(lo.CountBy(samples, match)) / float64(len(samples)) }
	t.Logf("RESULT samples %d: a worker free %.0f%%; free with due jobs river has not made available (scheduled) %.0f%%; free with due jobs not fetched (available) %.0f%%",
		len(samples), 100*float64(len(idle))/float64(len(samples)), share(func(s debugSample) bool { return s.running < 8 && s.hidden > 0 }), share(func(s debugSample) bool { return s.running < 8 && s.hidden == 0 && s.ready > 0 }))
	t.Logf("RESULT means: hidden due %.0f, ready due %.0f, available not due %.0f, scheduled not due %.0f",
		lo.MeanBy(samples, func(s debugSample) float64 { return float64(s.hidden) }), lo.MeanBy(samples, func(s debugSample) float64 { return float64(s.ready) }),
		lo.MeanBy(samples, func(s debugSample) float64 { return float64(s.early) }), lo.MeanBy(samples, func(s debugSample) float64 { return float64(s.asleep) }))
	t.Logf("RESULT runs by second  %v", ranIn)
	t.Logf("RESULT sends by second %v", sentIn)
	t.Logf("RESULT sends by account %v", perAccount)
	var seen []string
	for i, s := range samples {
		if i%5 == 0 && s.at.Sub(start) < 20*time.Second {
			seen = append(seen, fmt.Sprintf("%.1f:%d/%d/%d/%d/%d", s.at.Sub(start).Seconds(), s.hidden, s.ready, s.early, s.asleep, s.running))
		}
	}
	t.Logf("RESULT timeline s:hidden/ready/early/asleep/running %s", strings.Join(seen, " "))
}

func maps4245(m map[string]int) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}
