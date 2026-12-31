package contacterasure_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contactsource"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/testsendreceipt"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// The Unheld Workspace holds an address in every place that can name one no Contact has, and in the
// Events of a Contact who had it before.

// unheldAddress is the address no Contact of Unheld holds.
const unheldAddress = fixtures.OutboundMessageUnheldDestination

// The Erasure of an address no Contact holds leaves it in no table, whatever held it. A table added
// later is searched too, once a fixture row of it holds the address.
func TestAnErasureByAnAddressNoContactHoldsLeavesItNowhere(t *testing.T) {
	env := testhelper.Setup(t)
	held := testhelper.TablesHolding(t, env.SQLDB, unheldAddress)
	require.Equal(t, []string{
		"automation_runs", "automation_step_records", "business_event_deliveries", "captured_messages", "connection_subscribers", "consent_stamps",
		"contact_sources", "engagement_tracking_consents", "events", "frequency_counts", "outbound_messages", "rule_firings", "tracking_attempts", "webhook_deliveries",
	}, held)

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new(unheldAddress)})
	require.NoError(t, err)

	left := testhelper.TablesHolding(t, env.SQLDB, unheldAddress)
	assert.Empty(t, left)
	receipts := env.Unscoped.TestSendReceipt.Query().Where(testsendreceipt.ID(fixtures.TestSendReceiptUnheldID)).ExistX(t.Context())
	assert.False(t, receipts, "a receipt names the address by a digest, which the search cannot see")
}

// The Erasure of a Contact leaves its address only in the refusals it keeps.
func TestAnErasureOfAContactLeavesItsAddressOnlyInTheRefusalsItKeeps(t *testing.T) {
	env := testhelper.Setup(t)

	eraseErasable(t, env)

	left := testhelper.TablesHolding(t, env.SQLDB, fixtures.ContactErasableEmail)
	assert.Equal(t, []string{"suppressions", "unsubscribes"}, left)
}

// Events of an address no Contact holds go by the policy of their action, as a Contact's own do.
func TestAnErasureByAnAddressAnonymizesTheSystemEventsThatNameNoContact(t *testing.T) {
	env := testhelper.Setup(t)
	system := []int64{
		fixtures.EventUnheldSentID, fixtures.EventUnheldDeliveredID, fixtures.EventUnheldDelayedID, fixtures.EventUnheldDroppedID,
		fixtures.EventUnheldBouncedID, fixtures.EventUnheldComplainedID, fixtures.EventUnheldUnsubscribedID,
	}

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new(unheldAddress)})
	require.NoError(t, err)

	kept := env.Unscoped.Event.Query().Where(event.IDIn(system...), event.Anonymized(true)).Order(ent.Asc(event.FieldID)).IDsX(t.Context())
	assert.Equal(t, system, kept, "the rows stay for the figures")
	customExists := eventExists(t, env, fixtures.EventUnheldCustomID)
	assert.False(t, customExists, "a customer's own Event goes")
}

// An address a Contact had before leaves its Events, which stay the Contact's.
func TestAnErasureOfAFormerAddressLeavesTheContactItsEvents(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new(unheldAddress)})
	require.NoError(t, err)

	contactKept := contactExists(t, env, fixtures.ContactUnheldMonaID)
	assert.True(t, contactKept)
	for _, id := range []int64{fixtures.EventUnheldMonaOpenedID, fixtures.EventUnheldMonaCustomID, fixtures.EventUnheldMonaClickedID} {
		e := env.Unscoped.Event.GetX(ctx, id)
		assert.Equal(t, new(int64(fixtures.ContactUnheldMonaID)), e.ContactID)
		assert.Nil(t, e.Email)
		assert.Empty(t, e.SubjectID)
		assert.False(t, e.Anonymized)
	}
	assert.Equal(t, map[string]any{"plan": "silver"}, env.Unscoped.Event.GetX(ctx, fixtures.EventUnheldMonaCustomID).Properties)
	clicked := env.Unscoped.Event.GetX(ctx, fixtures.EventUnheldMonaClickedID)
	assert.Equal(t, map[string]any{"channel": "email", "surface": "transactional"}, clicked.Properties, "what repeats the address goes")
	assert.Empty(t, clicked.URL)
}

// Another Contact's Event that repeats the address loses that property and keeps every digit of the
// numbers beside it, at any depth.
func TestAnErasureOfAFormerAddressKeepsTheDigitsOfTheNumbersBesideIt(t *testing.T) {
	env := testhelper.Setup(t)

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new(unheldAddress)})
	require.NoError(t, err)

	e := env.Unscoped.Event.GetX(t.Context(), fixtures.EventUnheldMonaOrderedID)
	properties := exactProperties(t, env, fixtures.EventUnheldMonaOrderedID)
	assert.Nil(t, e.Email)
	assert.Equal(t, map[string]any{
		"orderId": json.Number("9007199254740993"),
		"order":   map[string]any{"amount": json.Number("1234567890.123456789"), "ids": []any{json.Number("9007199254740993")}},
	}, properties)
}

// An Event whose address stands only in its own column loses it there, and its properties are as
// they were sent.
func TestAnErasureOfAFormerAddressLeavesPropertiesThatDoNotRepeatIt(t *testing.T) {
	env := testhelper.Setup(t)

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new(unheldAddress)})
	require.NoError(t, err)

	e := env.Unscoped.Event.GetX(t.Context(), fixtures.EventUnheldMonaInvoicedID)
	properties := exactProperties(t, env, fixtures.EventUnheldMonaInvoicedID)
	assert.Nil(t, e.Email)
	assert.Equal(t, map[string]any{
		"orderId": json.Number("9007199254740993"),
		"order":   map[string]any{"amount": json.Number("1234567890.123456789"), "ids": []any{json.Number("9007199254740993")}},
	}, properties)
}

// exactProperties are the properties of the Event with each number as it is stored.
func exactProperties(t *testing.T, env *testhelper.TestEnv, id int64) map[string]any {
	t.Helper()
	documents, err := db.ExactDocuments[map[string]any](t.Context(), env.Unscoped.Event.Query().Where(event.ID(id)).Modify, event.FieldProperties)
	require.NoError(t, err)
	return documents[id]
}

// The copies of an Event a Contact's Enrollment and Rule Firing keep lose the address the Contact had
// before and keep the rest, every digit of a number included, and both stay.
func TestAnErasureOfAFormerAddressLeavesTheCopiesOfTheContactsEvents(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new(unheldAddress)})
	require.NoError(t, err)

	run := env.Unscoped.AutomationRun.GetX(ctx, fixtures.AutomationRunUnheldMonaID)
	copied := map[string]any{"channel": "email", "orderId": json.Number("9007199254740993"), "amount": json.Number("1234567890.123456789")}
	assert.EqualValues(t, copied, run.EventProperties)
	assert.Equal(t, new(events.RecipientKey(unheldAddress)), run.KeyValue)
	assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
	record := env.Unscoped.AutomationStepRecord.GetX(ctx, fixtures.AutomationStepRecordUnheldMonaID)
	assert.EqualValues(t, map[string]any{"plan": "silver", "billing": map[string]any{
		"orderId": json.Number("9007199254740993"), "amounts": []any{json.Number("1234567890.123456789")},
	}}, record.AwaitedProperties)
	assert.EqualValues(t, copied, env.Unscoped.RuleFiring.GetX(ctx, fixtures.RuleFiringUnheldMonaID).Properties)
}

// The Sources of a Contact that repeat the address it had go with the Erasure, and are found again from
// what its visit has left.
func TestAnErasureOfAFormerAddressFindsTheSourcesOfTheContactAnew(t *testing.T) {
	env := testhelper.Setup(t)
	sources := env.Unscoped.ContactSource.Query().Where(contactsource.ContactID(fixtures.ContactUnheldMonaID)).Order(ent.Asc(contactsource.FieldPosition))

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new(unheldAddress)})
	require.NoError(t, err)
	atOnce := sources.Clone().AllX(t.Context())
	env.PerformEnqueuedJobs(t, contactsources.FindArgs{})
	found := sources.Clone().AllX(t.Context())

	assert.Empty(t, atOnce)
	said := lo.Map(found, func(r *ent.ContactSource, _ int) []string {
		return []string{string(r.Position), string(r.Kind), r.UtmSource, r.UtmContent}
	})
	assert.Equal(t, [][]string{{"first", "email", "crm", ""}, {"last", "email", "crm", ""}}, said)
}

// A number a Contact had before leaves its Events when the Contact who has it now is erased; the
// Contact's own address stays in them.
func TestAnErasureOfAContactTakesItsNumberFromTheEventsOfWhoHadItBefore(t *testing.T) {
	env := testhelper.Setup(t)

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{ContactID: fixtures.ContactUnheldNilsID})
	require.NoError(t, err)

	e := env.Unscoped.Event.GetX(t.Context(), fixtures.EventUnheldMonaTextClickedID)
	assert.Equal(t, new(int64(fixtures.ContactUnheldMonaID)), e.ContactID)
	assert.Equal(t, fixtures.ContactUnheldMonaEmail, e.Email.String())
	assert.Nil(t, e.Phone)
	assert.Empty(t, e.URL)
	assert.Equal(t, map[string]any{"channel": "sms", "surface": "transactional"}, e.Properties)
}

// The kept webhook deliveries whose body names the address go, whoever they are about; one that names
// the Contact by the address of today stays.
func TestAnErasureByAnAddressDeletesTheWebhookDeliveriesThatNameIt(t *testing.T) {
	env := testhelper.Setup(t)

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new(unheldAddress)})
	require.NoError(t, err)

	kept := env.Unscoped.WebhookDelivery.Query().Where(webhookdelivery.WorkspaceID(fixtures.UnheldID)).Order(ent.Asc(webhookdelivery.FieldID)).IDsX(t.Context())
	assert.Equal(t, []int64{
		fixtures.WebhookDeliveryUnheldMonaNowID, fixtures.WebhookDeliveryUnheldLongerID,
		fixtures.WebhookDeliveryUnheldTextID, fixtures.WebhookDeliveryUnheldMonaTextID,
	}, kept)
}

// A delivery of an address that only ends as the erased one does is another person's.
func TestAnErasureOfAContactKeepsTheWebhookDeliveriesOfALongerAddress(t *testing.T) {
	env := testhelper.Setup(t)

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{ContactID: fixtures.ContactUnheldMonaID})
	require.NoError(t, err)

	kept := env.Unscoped.WebhookDelivery.Query().Where(webhookdelivery.WorkspaceID(fixtures.UnheldID)).Order(ent.Asc(webhookdelivery.FieldID)).IDsX(t.Context())
	assert.Equal(t, []int64{
		fixtures.WebhookDeliveryUnheldID, fixtures.WebhookDeliveryUnheldLongerID,
		fixtures.WebhookDeliveryUnheldTextID,
	}, kept)
}

// A visitor id of a platform the Workspace has no Event source of names nothing, not a Tracking
// attempt whose subject id is the same text.
func TestAnErasureByAVisitorOfAPlatformWithoutASourceTouchesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	id := contacterasure.Identifier{VisitorID: new("customer-42"), VisitorNamespace: visitornamespace.OfPlatform("segment")}

	err := erase(t, env, fixtures.UnheldID, id)
	require.NoError(t, err)

	kept := env.Unscoped.TrackingAttempt.Query().Where(trackingattempt.WorkspaceID(fixtures.UnheldID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.TrackingAttemptUnheldID, fixtures.TrackingAttemptUnheldTextID}, kept)
}

// An Erasure by an address or a visitor id nothing in the Workspace holds succeeds, is recorded as any
// other and leaves another Workspace's rows alone.
func TestAnErasureThatFindsNothingSucceedsAndIsRecorded(t *testing.T) {
	for what, id := range map[string]contacterasure.Identifier{
		"an unknown address":                {Address: new("nobody@initech.test")},
		"an unknown visitor":                {VisitorID: new("vis-nobody")},
		"another Workspace's address":       {Address: new(fixtures.ContactErasableEmail)},
		"another Workspace's device":        {VisitorID: new(fixtures.VisitorErasableVisitorID)},
		"another Workspace's anonymous one": {VisitorID: new(fixtures.VisitorAnonymousVisitorID)},
	} {
		t.Run(what, func(t *testing.T) {
			env := testhelper.Setup(t)

			err := erase(t, env, fixtures.UnheldID, id)
			require.NoError(t, err)

			erasableExists := contactExists(t, env, fixtures.ContactErasableID)
			assert.True(t, erasableExists)
			assert.Equal(t, fixtures.ContactErasableEmail, env.Unscoped.Event.GetX(t.Context(), fixtures.EventErasableSentID).Email.String())
			anonymousExists := eventExists(t, env, fixtures.EventAnonymousVisitorID)
			assert.True(t, anonymousExists)
			recorded := lo.Map(env.QueuedEnvelopes(t, systemevent.ContactErased), func(e events.Envelope, _ int) int64 { return e.WorkspaceID })
			assert.Equal(t, []int64{fixtures.UnheldID}, recorded)
		})
	}
}
