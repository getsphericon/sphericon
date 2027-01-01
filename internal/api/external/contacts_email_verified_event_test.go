package external_test

import (
	"fmt"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/tag"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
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
	// test writes: the create is the operation under test, or part of the sequence that is
	created, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)), EmailVerified: externalapi.NewOptBool(verified),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	return testhelper.Key(created.Response.ID)
}

// setEmailVerified says email is verified, or takes that back: a write that verifies names the
// address it is about.
func setEmailVerified(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client, id int64, email string, verified bool) {
	t.Helper()
	address, said := namedAddress(email, verified)
	_, err := updateContact(t, env, c, id, &externalapi.UpdateContactInput{Email: address, EmailVerified: said})
	require.NoError(t, err)
}

// An address that becomes verified records one Event, which the Contact's history shows with how it
// was verified, and a write that says it of a verified address records none.
func TestAnAddressThatBecomesVerifiedRecordsOneEvent(t *testing.T) {
	for name, tc := range map[string]struct {
		write func(*testing.T, *testhelper.TestEnv, *externalapi.Client) int64
		want  []string
	}{
		"a Contact created unverified": {func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) int64 {
			t.Helper()
			return createContactOf(t, c, "born@verified.example.com", false)
		}, []string{}},
		"a Contact created verified": {func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) int64 {
			t.Helper()
			return createContactOf(t, c, "born@verified.example.com", true)
		}, []string{"born@verified.example.com server"}},
		"an address that gets verified": {func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) int64 {
			t.Helper()
			setEmailVerified(t, env, c, fixtures.ContactStarkMoverID, fixtures.ContactStarkMoverEmail, true)
			return fixtures.ContactStarkMoverID
		}, []string{fixtures.ContactStarkMoverEmail + " server"}},
		"a new verified address": {func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) int64 {
			t.Helper()
			setEmailVerified(t, env, c, fixtures.ContactVerified1ID, "second@verified.example.com", true)
			return fixtures.ContactVerified1ID
		}, []string{"second@verified.example.com server"}},
		"said again by an update": {func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) int64 {
			t.Helper()
			setEmailVerified(t, env, c, fixtures.ContactVerified1ID, fixtures.ContactVerified1Email, true)
			return fixtures.ContactVerified1ID
		}, []string{}},
		"said again by an upsert": {func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) int64 {
			t.Helper()
			upsertOne(t, c, &externalapi.UpsertContactInput{
				Email: externalapi.NewOptNilEmailAddress(fixtures.ContactVerified1Email), EmailVerified: externalapi.NewOptBool(true),
			})
			return fixtures.ContactVerified1ID
		}, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := relocationClient(t, env)

			id := tc.write(t, env, c)

			recorded := verifications(t, env, id)
			assert.Equal(t, tc.want, recorded)
		})
	}
}

// The Contact's history holds a verification already: the address verified anew records another.
func TestAnAddressVerifiedAnewRecordsTheEventAgain(t *testing.T) {
	env := testhelper.Setup(t)
	c := peopleDeskContacts(t, env)
	const address, id = "again@peopledesk.test", int64(fixtures.ContactPeopleDeskAgainID)

	setEmailVerified(t, env, c, id, address, true)

	recorded := verifications(t, env, id)
	assert.Equal(t, []string{address + " server"}, recorded)
}

func TestAStrongerProofOfAVerifiedAddressRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := peopleDeskContacts(t, env)
	const address, id = "vouched@peopledesk.test", int64(fixtures.ContactPeopleDeskVouchedID)

	setEmailVerified(t, env, c, id, address, true)

	recorded := verifications(t, env, id)
	assert.Empty(t, recorded, "the address is verified already")
	stored := storedContact(t, env, id)
	assert.Equal(t, "server", string(lo.FromPtr(stored.EmailVerifiedVia)), "the server's proof is the stronger one")
}

// A press in a Captured message makes no Verified address (ADR 0058), so it records nothing.
func TestACapturedPressOfConfirmRecordsNoEvent(t *testing.T) {
	env := testhelper.Setup(t)
	const address, id = fixtures.ContactStarkMoverEmail, int64(fixtures.ContactStarkMoverID)

	pressConfirm(t, env, linktarget.Confirmation{Destination: address, WorkspaceID: fixtures.StarkID, ContactID: id, Captured: true})

	recorded := verifications(t, env, id)
	assert.Empty(t, recorded)
	stored := storedContact(t, env, id)
	assert.NotNil(t, stored.EmailVerifiedAt)
	assert.Equal(t, "person", string(lo.FromPtr(stored.EmailVerifiedVia)))
	assert.True(t, stored.EmailVerifiedCaptured)
}

// The person's press of Confirm verifies the address and records it once, and the real proof records
// it also after a captured one; a press on an address its person has verified records nothing.
func TestThePressOfConfirmRecordsTheEventOnce(t *testing.T) {
	for name, tc := range map[string]struct {
		address  string
		id       int64
		captured bool
		want     []string
	}{
		"a real press after a captured one": {"captured@peopledesk.test", fixtures.ContactPeopleDeskCapturedID, false, []string{"captured@peopledesk.test person"}},
		"a real press after a real one":     {"confirmed@peopledesk.test", fixtures.ContactPeopleDeskConfirmedID, false, []string{}},
		"a captured press after a real one": {"confirmed@peopledesk.test", fixtures.ContactPeopleDeskConfirmedID, true, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			pressConfirm(t, env, linktarget.Confirmation{Destination: tc.address, WorkspaceID: fixtures.PeopleDeskID, ContactID: tc.id, Captured: tc.captured})

			recorded := verifications(t, env, tc.id)
			assert.Equal(t, tc.want, recorded)
		})
	}
}

func TestTheServersWordAfterACapturedPressRecordsTheEvent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PeopleDeskID, apitokens.ScopeContactsWrite))
	const address, id = "captured@peopledesk.test", int64(fixtures.ContactPeopleDeskCapturedID)

	setEmailVerified(t, env, c, id, address, true)

	recorded := verifications(t, env, id)
	assert.Equal(t, []string{address + " server"}, recorded)
}

// PeopleDesk's live Automation on email.verified tags whom it enrolls.
func TestAnAutomationStartsWhenAnAddressIsVerified(t *testing.T) {
	env := testhelper.Setup(t)
	c := peopleDeskContacts(t, env)
	const address, id = "unverified@peopledesk.test", int64(fixtures.ContactPeopleDeskUnverifiedID)

	setEmailVerified(t, env, c, id, address, true)

	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, unfencedSteps(env))
	tags := env.Unscoped.Contact.GetX(t.Context(), id).QueryTags().Select(tag.FieldName).StringsX(t.Context())
	assert.Equal(t, []string{"welcomed"}, tags)
}

// PeopleDesk's endpoint takes email.verified.
func TestAWebhookReceivesAVerifiedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := peopleDeskContacts(t, env)

	createContactOf(t, c, "hooked@peopledesk.test", true)

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	deliveries := lo.Filter(env.QueuedDeliveries(t), func(d testhelper.QueuedDelivery, _ int) bool { return d.EventName == emailVerifiedAction })
	bodies := lo.Map(deliveries, func(d testhelper.QueuedDelivery, _ int) string { return string(d.Body) })
	require.NotEmpty(t, bodies)
	assert.Contains(t, bodies[0], `"data":{"contactId":`)
	assert.Contains(t, bodies[0], `"email":"hooked@peopledesk.test","via":"server"}`)
}

// Of the two addresses of PeopleDesk that contain "counted@", one has the Event.
func TestASegmentTestsThatAnAddressWasVerified(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PeopleDeskID, apitokens.ScopeContactsRead, apitokens.ScopeSegmentsRead))

	preview, err := c.SegmentsPreview(t.Context(), &externalapi.PreviewSegmentInput{
		Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"system","action":"email.verified","channels":["email"]},"filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"via","test":{"kind":"text","operator":"eq","value":"server"}}]},"operator":"atLeast","times":1},{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"contains","value":"counted@peopledesk.test"}}]}`)),
	})

	require.NoError(t, err)
	assert.Equal(t, int32(1), preview.Count)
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
			out, err := testhelper.Module[*contacts.Intake](env).Import(t.Context(), scoped.New(env.DB, fixtures.AcmeID), contacts.ImportInput{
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
			ofAcme := lo.Filter(stored, func(e *ent.Event, _ int) bool { return e.WorkspaceID == fixtures.AcmeID })
			wasHistory := lo.Map(ofAcme, func(e *ent.Event, _ int) bool { return events.WasHistory(e) })
			assert.Equal(t, []bool{true}, wasHistory)
			evaluated := lo.Map(env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind()), func(e *ent.Event, _ int) string { return e.Action })
			assert.NotContains(t, evaluated, emailVerifiedAction)
			hooked := lo.Map(env.EventJobs(t, jobs.WebhookEventArgs{}.Kind()), func(e events.Envelope, _ int) string { return e.Name })
			assert.NotContains(t, hooked, emailVerifiedAction)
		})
	}
}
