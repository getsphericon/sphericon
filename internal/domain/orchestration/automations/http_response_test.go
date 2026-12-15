package automations_test

import (
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The kept response (ADR 0161): an HTTP step that gets a 2xx keeps its status and, when it is a JSON
// object, its body, which the Steps after it read as `http.<name>`.

// respondedFlow is a live Automation of the fixtures, on an env whose clock the test moves, whose first
// Step is the HTTP step named `coupon`, followed by the Steps its definition holds; trigger is the
// action it starts on. Its fixture Enrollment (runID, of contact) stands on the HTTP step, the clock
// at the moment it reached it.
type respondedFlow struct {
	env          *testhelper.TestEnv
	clock        *testhelper.Clock
	automationID int64
	trigger      string
	call         automationstep.ID
	runID        int64
	contact      *ent.Contact
}

// respondOn stands the fixture Enrollment runID, which stands on its Automation's HTTP step, on an
// env of its own.
func respondOn(t *testing.T, runID int64) respondedFlow {
	t.Helper()
	env, clock := awaitedEnv(t)
	run, _ := standingOn(t, env, clock, runID)
	version := liveVersionOf(t, env, run.AutomationID)
	contact, err := env.Unscoped.Contact.Get(t.Context(), run.ContactID)
	require.NoError(t, err)
	return respondedFlow{
		env: env, clock: clock, automationID: run.AutomationID, trigger: version.TriggerAction, call: version.Steps.Steps[0].ID,
		runID: runID, contact: contact,
	}
}

// answer makes the call of the HTTP step the Enrollment stands on, the hook answering status with
// body.
func (f respondedFlow) answer(t *testing.T, runID int64, status int, body string) {
	t.Helper()
	// test writes: the hook's answer is the operation under test of every caller: the step keeps or drops it, and the caller asserts what keeping it (or the body it could not keep) does
	stepper := automations.NewStepExecution(f.env.Bus, testhelper.Module[*outboundmessages.Module](f.env), testhelper.Module[*contacts.Module](f.env), testhelper.Module[*notifies.Module](f.env), noFence, f.env.Cipher, httpResponse{status: status, body: body}, f.clock.Now)
	// test writes: ExecuteHTTP is the operation under test: every caller asserts what the step keeps of the hook's answer
	_, err := stepper.ExecuteHTTP(t.Context(), f.env.DB.Scoped(fixtures.OrScenariosID), automations.ExecuteHTTPInput{
		RunID: runID, StepID: f.env.CurrentStepID(t, runID), Attempt: jobrun.Attempt{Number: 1, Limit: 3, CreatedAt: f.clock.Now()},
	})
	require.NoError(t, err)
}

// run drives the queued Steps on the env's clock until none is left, unfenced: the env's one
// connection holds the test's transaction. A wait still ahead holds the Enrollment on it.
func (f respondedFlow) run(t *testing.T) {
	t.Helper()
	f.env.RunQueuedSteps(t, automations.NewStepExecution(f.env.Bus, testhelper.Module[*outboundmessages.Module](f.env), testhelper.Module[*contacts.Module](f.env), testhelper.Module[*notifies.Module](f.env), noFence, f.env.Cipher, nil, f.clock.Now))
}

// record is the Enrollment's record of the Step step.
func (f respondedFlow) record(t *testing.T, runID int64, step automationstep.ID) *ent.AutomationStepRecord {
	t.Helper()
	found, err := f.env.Unscoped.AutomationStepRecord.Query().
		Where(automationsteprecord.RunID(runID), automationsteprecord.StepID(step)).
		Only(t.Context())
	require.NoError(t, err, "one record of the Step")
	return found
}

// An email after the HTTP step prints the code the hook answered with. A body the step cannot keep
// prints nothing, the status still prints, and the step's record says why the body was dropped.
func TestAnEmailAfterTheHTTPStepPrintsItsResponse(t *testing.T) {
	for name, c := range map[string]struct {
		status  int
		body    string
		prints  string
		dropped *automationstep.BodyDropped
	}{
		"a JSON object": {http.StatusOK, `{"code":"X1"}`, "Coupon [X1] answered [200]", nil},
		"an HTML page":  {http.StatusOK, `<html><body>Thanks</body></html>`, "Coupon [] answered [200]", new(automationstep.BodyNotJSON)},
		"a JSON array":  {http.StatusCreated, `[{"code":"X1"}]`, "Coupon [] answered [201]", new(automationstep.BodyNotObject)},
		"over 32 KiB":   {http.StatusOK, `{"code":"X1","pad":"` + strings.Repeat("a", 33<<10) + `"}`, "Coupon [] answered [200]", new(automationstep.BodyTooLarge)},
		"a NUL inside":  {http.StatusOK, `{"code":"X\u00001"}`, "Coupon [] answered [200]", new(automationstep.BodyNotJSON)},
	} {
		t.Run(name, func(t *testing.T) {
			f := respondOn(t, fixtures.AutomationRunRespondedMailID)
			contact, runID := f.contact, f.runID

			f.answer(t, runID, c.status, c.body)
			record := f.record(t, runID, f.call)
			f.clock.Advance(time.Minute)
			f.run(t)

			sent := f.env.CustomerMail.To(lo.FromPtr(contact.Email).String())
			subjects := lo.Map(sent, func(m messaging.EmailMessage, _ int) string { return m.Subject })
			require.Equal(t, []string{"Your coupon"}, subjects)
			assert.Contains(t, sent[0].Text, c.prints)
			status := statusOf(t, f.env, runID)
			assert.Equal(t, c.dropped, record.HTTPDropped)
			assert.Equal(t, automationrun.ProgressStateCompleted, status, "a dropped body moves the Enrollment on all the same")
		})
	}
}

// A Contact's custom field named `http` never stands in for the responses an Enrollment keeps.
func TestACustomFieldNamedHTTPNeverStandsInForTheKeptResponse(t *testing.T) {
	// The fixture Contact holds the forged `http` custom field, status 999 and code "forged".
	f := respondOn(t, fixtures.AutomationRunRespondedMailAtOnceID)
	contact, runID := f.contact, f.runID

	f.answer(t, runID, http.StatusOK, `<p>no json</p>`)
	f.run(t)

	sent := f.env.CustomerMail.To(lo.FromPtr(contact.Email).String())
	subjects := lo.Map(sent, func(m messaging.EmailMessage, _ int) string { return m.Subject })
	require.Equal(t, []string{"Your coupon"}, subjects)
	assert.Contains(t, sent[0].Text, "Coupon [] answered [200]")
}

// A Branch testing the kept response's code takes its path when the hook answered X1, and goes
// otherwise when it answered another code or a body the step could not keep: with no copy the test
// fails.
func TestABranchTestsTheKeptResponse(t *testing.T) {
	for name, c := range map[string]struct {
		body string
		path func(b automationstep.Branch) automationstep.ID
	}{
		"the code it tests": {`{"code":"X1"}`, func(b automationstep.Branch) automationstep.ID { return b.Paths[0].ID }},
		"another code":      {`{"code":"Y2"}`, func(b automationstep.Branch) automationstep.ID { return b.Otherwise.ID }},
		"no body kept":      {`not json`, func(b automationstep.Branch) automationstep.ID { return b.Otherwise.ID }},
	} {
		t.Run(name, func(t *testing.T) {
			f := respondOn(t, fixtures.AutomationRunRespondedBranchID)
			runID := f.runID
			branch := f.branch(t)

			f.answer(t, runID, http.StatusOK, c.body)
			f.run(t)

			taken := f.record(t, runID, judgeID).PathID
			want := c.path(branch)
			assert.Equal(t, want, lo.FromPtr(taken))
		})
	}
}

// branch is the live version's Branch judgeID.
func (f respondedFlow) branch(t *testing.T) automationstep.Branch {
	t.Helper()
	live, err := testhelper.Module[*automations.Module](f.env).Get(t.Context(), f.env.DB.Scoped(fixtures.OrScenariosID), f.automationID)
	require.NoError(t, err)
	version, _ := versioneddefinition.LiveAndDraft(live)
	st, ok := automationstep.NewIndex(version.Steps).Step(judgeID)
	require.True(t, ok)
	return st.Payload.(automationstep.Branch)
}

// The kept response is on the HTTP step's record while the Enrollment runs, and the status and the
// body are cleared in the move that ends it; why a body was dropped stays.
func TestTheKeptResponseIsClearedWhenTheEnrollmentEnds(t *testing.T) {
	for name, c := range map[string]struct {
		body    string
		dropped *automationstep.BodyDropped
	}{
		"a kept body":    {`{"code":"X1"}`, nil},
		"a dropped body": {`<html></html>`, new(automationstep.BodyNotJSON)},
	} {
		t.Run(name, func(t *testing.T) {
			f := respondOn(t, fixtures.AutomationRunRespondedWaitID)
			runID := f.runID
			f.answer(t, runID, http.StatusOK, c.body)
			whileRunning := f.record(t, runID, f.call)

			f.clock.Advance(time.Minute)
			f.run(t)

			afterTheEnd := f.record(t, runID, f.call)
			status := statusOf(t, f.env, runID)
			assert.Equal(t, automationrun.ProgressStateCompleted, status)
			assert.Equal(t, int32(http.StatusOK), lo.FromPtr(whileRunning.HTTPStatus), "kept while it runs")
			assert.Nil(t, afterTheEnd.HTTPStatus, "the status is cleared when it ends")
			assert.Nil(t, afterTheEnd.HTTPBody, "the body is cleared when it ends")
			assert.Equal(t, c.dropped, afterTheEnd.HTTPDropped, "why the body was dropped stays")
		})
	}
}

// An HTTP step that is the Enrollment's last Step completes it and keeps no response, only why it
// dropped a body: nothing comes after it to read one.
func TestAnHTTPStepThatCompletesTheEnrollmentKeepsNoResponse(t *testing.T) {
	f := respondOn(t, fixtures.AutomationRunRespondedBareID)
	runID := f.runID

	f.answer(t, runID, http.StatusOK, `{"code":"X1"}`)

	record := f.record(t, runID, f.call)
	status := statusOf(t, f.env, runID)
	assert.Equal(t, automationrun.ProgressStateCompleted, status)
	assert.Nil(t, record.HTTPStatus)
	assert.Nil(t, record.HTTPBody)
}

// The Enrollment resource returns the responses its HTTP steps kept, by name, while it runs.
func TestAnEnrollmentReturnsItsKeptResponses(t *testing.T) {
	env := testhelper.Setup(t) // the fixture Enrollment stands on its wait, its HTTP step having kept the answer 202 {"code":"X1"}

	run, err := testhelper.Module[*automations.Module](env).Enrollment(t.Context(), env.DB.Scoped(fixtures.OrScenariosID), fixtures.AutomationRespondedWaitID, fixtures.AutomationRunRespondedKeptID)
	require.NoError(t, err)
	kept := automations.KeptResponses(run)

	assert.Equal(t, []automations.KeptResponse{{Name: "coupon", Status: http.StatusAccepted, Body: map[string]any{"code": "X1"}}}, kept)
}
