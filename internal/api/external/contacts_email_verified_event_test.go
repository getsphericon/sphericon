package external_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// The System event email.verified (ADR 0428): an address that becomes verified records it, once.

const emailVerifiedAction = "email.verified"

// verifications are how each queued email.verified of the Contact says its address was verified, in
// the order they were published.
func verifications(t *testing.T, env *testhelper.TestEnv, contactID int64) []string {
	t.Helper()
	return lo.Map(env.QueuedMatching(t, emailVerifiedAction, map[string]any{"contactId": contactID}),
		func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["email"], " ", m.Data["via"]) })
}

func createContactOf(t *testing.T, c *externalapi.Client, email string, verified bool) int64 {
	t.Helper()
	// test writes: the create is the operation under test, or the setup of the change that is
	created, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)), EmailVerified: externalapi.NewOptBool(verified),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	return testhelper.Key(created.Response.ID)
}

// setEmailVerified says email is verified, or takes that back: a write that verifies names the
// address it is about.
func setEmailVerified(t *testing.T, c *externalapi.Client, id int64, email string, verified bool) {
	t.Helper()
	_, err := updateContact(t, c, id, &externalapi.UpdateContactInput{
		Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)), EmailVerified: externalapi.NewOptBool(verified),
	})
	require.NoError(t, err)
}

func TestAnAddressThatBecomesVerifiedRecordsOneEvent(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)

	silent := createContactOf(t, c, "later@verified.example.com", false)
	born := createContactOf(t, c, "born@verified.example.com", true)
	beforeItIsSaid := verifications(t, env, silent)
	setEmailVerified(t, c, silent, "later@verified.example.com", true)
	setEmailVerified(t, c, silent, "later@verified.example.com", true)
	upsertOne(t, c, &externalapi.UpsertContactInput{
		Email: externalapi.NewOptNilEmailAddress("later@verified.example.com"), EmailVerified: externalapi.NewOptBool(true),
	})

	ofSilent, ofBorn := verifications(t, env, silent), verifications(t, env, born)

	assert.Empty(t, beforeItIsSaid)
	assert.Equal(t, []string{"later@verified.example.com server"}, ofSilent)
	assert.Equal(t, []string{"born@verified.example.com server"}, ofBorn)
}

func TestAnAddressVerifiedAnewRecordsTheEventAgain(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)
	id := createContactOf(t, c, "first@verified.example.com", true)

	setEmailVerified(t, c, id, "first@verified.example.com", false)
	setEmailVerified(t, c, id, "first@verified.example.com", true)
	_, err := updateContact(t, c, id, &externalapi.UpdateContactInput{
		Email: externalapi.NewOptNilEmailAddress("second@verified.example.com"), EmailVerified: externalapi.NewOptBool(true),
	})
	require.NoError(t, err)
	recorded := verifications(t, env, id)

	assert.Equal(t, []string{
		"first@verified.example.com server", "first@verified.example.com server", "second@verified.example.com server",
	}, recorded)
}

// A stronger proof of an address a Connection was taken at its word for takes its place, and the
// address was verified all along.
func TestAStrongerProofOfAVerifiedAddressRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)
	// test writes: no door vouches for a Connection yet, so the module writes the address the server's proof is about
	res, err := testhelper.Module[*contacts.Module](env).Upsert(t.Context(), env.DB.Scoped(fixtures.StarkID), createdvia.DataSource,
		contacts.UpsertInput{Email: new("vouched@verified.example.com"), EmailVerified: patch.Set(emailverifiedvia.Connection)}.Proven(true))
	require.NoError(t, err)

	setEmailVerified(t, c, res.Contact.ID, "vouched@verified.example.com", true)
	recorded := verifications(t, env, res.Contact.ID)

	assert.Equal(t, []string{"vouched@verified.example.com connection"}, recorded)
}

// The person's press of Confirm verifies the address and records it once. A press in a Captured message
// makes no Verified address (ADR 0058), so it records nothing, and the real proof after it does.
func TestThePressOfConfirmRecordsTheEventUnlessItWasCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)
	const address = "press@verified.example.com"
	id := createContactOf(t, c, address, false)
	link := linktarget.Confirmation{Destination: address, WorkspaceID: fixtures.StarkID, ContactID: id}
	capturedLink := link
	capturedLink.Captured = true

	pressConfirm(t, env, capturedLink)
	afterCaptured := verifications(t, env, id)
	pressConfirm(t, env, link)
	pressConfirm(t, env, link)
	pressConfirm(t, env, capturedLink)
	afterReal := verifications(t, env, id)

	assert.Empty(t, afterCaptured)
	assert.Equal(t, []string{address + " person"}, afterReal)
}

func TestTheServersWordAfterACapturedPressRecordsTheEvent(t *testing.T) {
	env := testhelper.Setup(t)
	c := relocationClient(t, env)
	const address = "press@verified.example.com"
	id := createContactOf(t, c, address, false)

	pressConfirm(t, env, linktarget.Confirmation{Destination: address, WorkspaceID: fixtures.StarkID, ContactID: id, Captured: true})
	setEmailVerified(t, c, id, address, true)
	recorded := verifications(t, env, id)

	assert.Equal(t, []string{address + " server"}, recorded)
}

func TestTheContactsHistoryShowsHowTheAddressWasVerified(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	id := createContactOf(t, c, "history@verified.example.com", true)

	page, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](id)),
		Action: siteapi.NewOptString(emailVerifiedAction),
	})
	require.NoError(t, err)

	shown := lo.Map(page.Items, func(item siteapi.SiteEventResource, _ int) string {
		raw, err := item.MarshalJSON()
		require.NoError(t, err)
		return string(raw)
	})

	require.NotEmpty(t, shown)
	assert.Contains(t, shown[0], `"via":"server"`)
}

func TestAnAutomationStartsWhenAnAddressIsVerified(t *testing.T) {
	env := connectWhatsApp(t)
	automations := automationClient(t, env)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	a := createAutomation(t.Context(), t, automations, testhelper.ExternalTrigger(emailVerifiedAction), emailStep(t, "Welcome"))
	require.NoError(t, publishAutomation(t.Context(), automations, a))

	id := createContactOf(t, c, "welcome@verified.example.com", false)
	runTriggered(t, env)
	beforeVerified := messagesOf(t, env, a.ID)
	setEmailVerified(t, c, id, "welcome@verified.example.com", true)
	runTriggered(t, env)

	sent := messagesOf(t, env, a.ID)

	assert.Empty(t, beforeVerified)
	assert.Equal(t, []string{"email sent "}, sent)
}

func TestAWebhookReceivesAVerifiedAddress(t *testing.T) {
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	t.Cleanup(receiver.Close)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(receiver.URL))
	hooks := env.ExternalScoped(t, apitokens.ScopeWebhooksRead, apitokens.ScopeWebhooksWrite)
	// test writes: the endpoint that selects the event is the setup of the delivery under test
	_, err := hooks.WebhooksCreate(t.Context(), &externalapi.CreateWebhookInput{
		URL: receiver.URL, EventTypes: []externalapi.WebhookEventSelectionInput{testhelper.ExternalSystemWebhook(emailVerifiedAction)},
	}, externalapi.WebhooksCreateParams{})
	require.NoError(t, err)

	createContactOf(t, env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite), "hooked@verified.example.com", true)
	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	deliveries := lo.Filter(env.QueuedDeliveries(t), func(d testhelper.QueuedDelivery, _ int) bool { return d.EventName == emailVerifiedAction })
	bodies := lo.Map(deliveries, func(d testhelper.QueuedDelivery, _ int) string { return string(d.Body) })

	require.NotEmpty(t, bodies)
	assert.Contains(t, bodies[0], `"data":{"contactId":`)
	assert.Contains(t, bodies[0], `"email":"hooked@verified.example.com","via":"server"}`)
}

func TestASegmentTestsThatAnAddressWasVerified(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeSegmentsRead)
	createContactOf(t, c, "counted@verified.example.com", true)
	createContactOf(t, c, "not.counted@verified.example.com", false)

	preview, err := c.SegmentsPreview(t.Context(), &externalapi.PreviewSegmentInput{
		Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"system","action":"email.verified","channels":["email"]},"filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"via","test":{"kind":"text","operator":"eq","value":"server"}}]},"operator":"atLeast","times":1},{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"contains","value":"counted@verified.example.com"}}]}`)),
	})
	require.NoError(t, err)

	assert.EqualValues(t, 1, preview.Count)
}

// An address brought as history is recorded and starts nothing: no Automation and no webhook.
func TestAVerifiedAddressBroughtAsHistoryStartsNothing(t *testing.T) {
	const email = "moved@verified.example.com"
	for name, bring := range map[string]func(t *testing.T, env *testhelper.TestEnv){
		"a Backfill": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
			// test writes: the Backfill is the operation under test
			_, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
				Backfill: externalapi.NewOptBool(true),
				Contacts: []externalapi.UpsertContactInput{{Email: externalapi.NewOptNilEmailAddress(email), EmailVerified: externalapi.NewOptBool(true)}},
			}, externalapi.ContactsBatchUpsertParams{})
			require.NoError(t, err)
		},
		"an import": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			// test writes: the import's write is the operation under test: no file says an address is verified yet
			out, err := testhelper.Module[*contacts.Intake](env).Import(t.Context(), env.DB.Scoped(fixtures.AcmeID), contacts.ImportInput{
				Cause: events.Import(42),
				Rows:  []contacts.IntakeInput{{Email: new(email), EmailVerified: patch.Set(emailverifiedvia.Import)}},
			})
			require.NoError(t, err)
			require.NoError(t, out.Items[0].Err)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			bring(t, env)

			stored := env.StoredEvents(t, emailVerifiedAction)
			wasHistory := lo.Map(stored, func(e *ent.Event, _ int) bool { return events.WasHistory(e) })
			assert.Equal(t, []bool{true}, wasHistory)
			evaluated := lo.Map(env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind()), func(e *ent.Event, _ int) string { return e.Action })
			assert.NotContains(t, evaluated, emailVerifiedAction)
			hooked := lo.Map(env.EventJobs(t, jobs.WebhookEventArgs{}.Kind()), func(e events.Envelope, _ int) string { return e.Name })
			assert.NotContains(t, hooked, emailVerifiedAction)
		})
	}
}
