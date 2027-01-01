package contacterasure_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackedlink"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The Unheld Workspace also holds a phone number no Contact has in every place that can name one, and
// in what a Contact who had it before keeps.

// unheldNumber is the number no Contact of Unheld holds.
const unheldNumber = "+14155553399"

// eraseUnheldNumber erases unheldNumber, typed as a person writes it.
func eraseUnheldNumber(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new("+1 (415) 555-3399")})
	require.NoError(t, err)
}

// The Erasure of a number no Contact holds leaves it in no table, whatever held it, and no text to it
// keeps a provider reference or a short link.
func TestAnErasureByANumberNoContactHoldsLeavesItNowhere(t *testing.T) {
	env := testhelper.Setup(t)
	held := testhelper.TablesHolding(t, env.SQLDB, unheldNumber)
	require.Equal(t, []string{
		"automation_runs", "automation_step_records", "business_event_deliveries", "confirmations",
		"engagement_tracking_consents", "events", "frequency_counts", "outbound_messages", "rule_firings", "suppressions",
		"tracking_attempts", "unsubscribes", "webhook_deliveries",
	}, held)

	eraseUnheldNumber(t, env)

	left := testhelper.TablesHolding(t, env.SQLDB, unheldNumber)
	assert.Empty(t, left)
	// A link writes the number escaped, which the search for it does not see.
	escaped := testhelper.TablesHolding(t, env.SQLDB, "%2B"+unheldNumber[1:])
	assert.Empty(t, escaped)
	texts := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.IDIn(fixtures.OutboundMessageUnheldTextID, fixtures.OutboundMessageUnheldMonaTextID)).
		Order(ent.Asc(outboundmessage.FieldID)).AllX(t.Context())
	type kept struct {
		ContactID         *int64
		Destination       string
		ProviderMessageID *string
		State             deliverystate.State
		Sent              bool
	}
	assert.Equal(t, []kept{{State: deliverystate.Sent, Sent: true}, {State: deliverystate.Sent, Sent: true}},
		lo.Map(texts, func(m *ent.OutboundMessage, _ int) kept {
			return kept{m.ContactID, m.Destination, m.ProviderMessageID, m.DeliveryState, m.SentAt != nil}
		}))
	links := env.Unscoped.TrackedLink.Query().Where(trackedlink.WorkspaceID(fixtures.UnheldID)).IDsX(t.Context())
	assert.Empty(t, links)
}

// A number a Contact had before leaves that Contact and its Events in place, without the number.
func TestAnErasureOfAFormerNumberLeavesTheContactItsEvents(t *testing.T) {
	env := testhelper.Setup(t)

	eraseUnheldNumber(t, env)

	kept := contactExists(t, env, fixtures.ContactUnheldMonaID)
	assert.True(t, kept)
	for _, id := range []int64{fixtures.EventUnheldMonaTextSentID, fixtures.EventUnheldMonaTextCustomID} {
		e := env.Unscoped.Event.GetX(t.Context(), id)
		assert.Equal(t, new(int64(fixtures.ContactUnheldMonaID)), e.ContactID)
		assert.Nil(t, e.Phone)
		assert.False(t, e.Anonymized)
	}
	custom := env.Unscoped.Event.GetX(t.Context(), fixtures.EventUnheldMonaTextCustomID)
	run := env.Unscoped.AutomationRun.GetX(t.Context(), fixtures.AutomationRunUnheldMonaTextID)
	firing := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringUnheldMonaTextID)
	assert.Equal(t, map[string]any{"plan": "silver"}, custom.Properties)
	assert.EqualValues(t, map[string]any{"channel": "sms"}, run.EventProperties)
	assert.EqualValues(t, map[string]any{"channel": "sms"}, firing.Properties)
	remaining := env.Unscoped.Event.Query().Where(event.Phone(unheldNumber)).IDsX(t.Context())
	assert.Empty(t, remaining)
}

// The refusals that stood for the number refuse it still, by its hash.
func TestAnErasureByANumberKeepsRefusingIt(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.UnheldID)
	check := func() skipreason.Reason {
		dec, err := eligibility.New().Check(t.Context(), s, eligibility.CheckInput{
			Channel: channels.SMS, Destination: unheldNumber, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
		})
		require.NoError(t, err)
		return dec.Reason
	}

	eraseUnheldNumber(t, env)

	suppressed := check()
	// The Suppression is lifted, to see the opt-out refuse on its own.
	// test writes: lifting the Suppression is how the opt-out is read alone
	err := testhelper.Module[*suppressions.Module](env).Remove(t.Context(), s, fixtures.SuppressionUnheldTextID)
	require.NoError(t, err)
	optedOut := check()
	assert.Equal(t, skipreason.Suppressed, suppressed)
	assert.Equal(t, skipreason.UnsubscribedEverything, optedOut)
}

// A Contact that holds the number is erased whole, its email address included.
func TestAnErasureByTheNumberOfAContactErasesTheContact(t *testing.T) {
	env := testhelper.Setup(t)

	err := erase(t, env, fixtures.InitechID, contacterasure.Identifier{Address: new(fixtures.ContactErasablePhone)})
	require.NoError(t, err)

	kept := contactExists(t, env, fixtures.ContactErasableID)
	assert.False(t, kept)
	number := testhelper.TablesHolding(t, env.SQLDB, fixtures.ContactErasablePhone)
	assert.Empty(t, number)
	email := testhelper.TablesHolding(t, env.SQLDB, fixtures.ContactErasableEmail)
	assert.Equal(t, []string{"suppressions", "unsubscribes"}, email)
}

// An unknown number is erased like any other, recorded as named by a phone, and another Workspace's
// Contact that holds it stays.
func TestAnErasureOfAnUnknownNumberSucceedsAndTouchesNoOtherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new(fixtures.ContactErasablePhone)})
	require.NoError(t, err)

	other := contactExists(t, env, fixtures.ContactErasableID)
	assert.True(t, other)
	recorded := testhelper.Queued[*contactevents.ContactErased](t, env, systemevent.ContactErased)
	type record struct {
		WorkspaceID int64
		Kind        contactevents.IdentifierKind
		PhoneHash   string
		SubjectID   string
	}
	assert.Equal(t, []record{{fixtures.UnheldID, contactevents.IdentifiedByPhone, sha256Hex(fixtures.ContactErasablePhone), ""}},
		lo.Map(recorded, func(e *contactevents.ContactErased, _ int) record {
			return record{e.WorkspaceID, e.IdentifierKind, e.PhoneHash, e.SubjectID}
		}))
}

// A number without a country code is refused on `address`, and nothing is erased.
func TestAnErasureByANumberWithoutACountryCodeIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	err := erase(t, env, fixtures.UnheldID, contacterasure.Identifier{Address: new("(415) 555-3399")})

	require.ErrorIs(t, err, contacterasure.ErrInvalidAddress)
	texts := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Destination(unheldNumber)).
		Order(ent.Asc(outboundmessage.FieldID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.OutboundMessageUnheldTextID, fixtures.OutboundMessageUnheldMonaTextID}, texts)
}

// The lookup of a number shows its Events and delivery records, and after the Erasure only the kept
// refusals.
func TestALookupOfANumberShowsWhatItsErasureRemoves(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.UnheldID)
	erasure := testhelper.Module[*contacterasure.UseCase](env)

	before, err := erasure.Lookup(t.Context(), s, unheldNumber)
	require.NoError(t, err)
	eraseUnheldNumber(t, env)
	after, err := erasure.Lookup(t.Context(), s, unheldNumber)
	require.NoError(t, err)

	counts := func(h contacterasure.Holdings) []int {
		return []int{h.Events, h.DeliveryRecords, h.UnsettledDeliveries, h.CapturedMessages, h.Unsubscribes, h.Suppressions}
	}
	assert.Equal(t, []int{5, 2, 1, 0, 1, 1}, counts(before))
	assert.Equal(t, []int{0, 0, 0, 0, 1, 1}, counts(after))
	assert.False(t, before.ContactHeld)
}

// The lookup of a number a Contact holds shows the Contact.
func TestALookupOfTheNumberOfAContactShowsTheContact(t *testing.T) {
	env := testhelper.Setup(t)

	held, err := testhelper.Module[*contacterasure.UseCase](env).Lookup(t.Context(), scoped.New(env.DB, fixtures.InitechID), fixtures.ContactErasablePhone)
	require.NoError(t, err)

	assert.True(t, held.ContactHeld)
}
