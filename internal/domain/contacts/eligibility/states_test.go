package eligibility_test

import (
	"context"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// matrixDay is when the eligibility matrix's opt-outs, Suppressions and Confirmations were made
// (fixtures/unsubscribes.yml, suppressions.yml, confirmations.yml).
var matrixDay = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// none is a Contact's standing on a Channel it has no Destination on.
var none = eligibility.ChannelState{State: eligibility.StateNone}

// statesOf reads the Channel states of every Contact of a Workspace in one call.
func statesOf(t *testing.T, env *testhelper.TestEnv, ws int64) map[int64]eligibility.ContactStates {
	t.Helper()
	s := env.DB.Scoped(ws)
	contacts, err := s.Contact().Query().Order(ent.Asc(contact.FieldID)).All(t.Context())
	require.NoError(t, err)
	states, err := eligibility.New().ChannelStates(t.Context(), s, contacts)
	require.NoError(t, err)
	return states
}

// Each state of the matrix reads as Send eligibility has it for a Broadcast, with what stands
// behind it: the scopes opted out of and when, the Suppression's reason, the Confirmation's
// provenance, on email and on sms; a Contact without a phone has no sms Destination.
func TestChannelStatesOfTheMatrix(t *testing.T) {
	env := testhelper.Setup(t)

	states := statesOf(t, env, fixtures.TyrellID)

	assert.Equal(t, eligibility.ContactStates{
		channels.Email:    eligibility.ChannelState{Destination: fixtures.TyrellMatrixCleanEmail, State: eligibility.StateMayReceive},
		channels.SMS:      eligibility.ChannelState{Destination: fixtures.TyrellMatrixCleanPhone, State: eligibility.StateNeedsConfirmation},
		channels.Telegram: none,
	}, states[fixtures.TyrellMatrixCleanID])
	assert.Equal(t, eligibility.ContactStates{
		channels.Email: eligibility.ChannelState{
			Destination: fixtures.TyrellMatrixSuppressedEmail, State: eligibility.StateSuppressed,
			Suppression: &eligibility.SuppressionFact{Reason: entsuppression.ReasonBounce, At: matrixDay},
		},
		channels.SMS:      none,
		channels.Telegram: none,
	}, states[fixtures.TyrellMatrixSuppressedID])
	everything := eligibility.OptOut{Scope: sendingsource.Everything(), At: matrixDay}
	assert.Equal(t, eligibility.ContactStates{
		channels.Email: eligibility.ChannelState{
			Destination: fixtures.TyrellMatrixUnsubEverythingEmail, State: eligibility.StateOptedOut,
			OptOuts: []eligibility.OptOut{everything}, OptedOutBy: &everything,
		},
		channels.SMS: eligibility.ChannelState{
			Destination: fixtures.TyrellMatrixUnsubEverythingPhone, State: eligibility.StateOptedOut,
			OptOuts: []eligibility.OptOut{everything}, OptedOutBy: &everything,
			Confirmation: &eligibility.ConfirmationFact{
				Provenance: confirmation.ProvenanceImported, At: matrixDay,
				Wording: new(tyrellWording), Source: new("checkout form"), Brand: new("Tyrell"),
			},
		},
		channels.Telegram: none,
	}, states[fixtures.TyrellMatrixUnsubEverythingID])
	broadcasts := eligibility.OptOut{Scope: sendingsource.Broadcasts(), At: matrixDay}
	assert.Equal(t, eligibility.ChannelState{
		Destination: fixtures.TyrellMatrixUnsubBroadcastsEmail, State: eligibility.StateOptedOut,
		OptOuts: []eligibility.OptOut{broadcasts}, OptedOutBy: &broadcasts,
	}, states[fixtures.TyrellMatrixUnsubBroadcastsID][channels.Email], "the opt-out of Broadcasts is what stops them")
	assert.Equal(t, eligibility.ChannelState{
		Destination: fixtures.TyrellMatrixUnsubAutomationEmail, State: eligibility.StateMayReceive,
		OptOuts: []eligibility.OptOut{{Scope: sendingsource.Automation(fixtures.AutomationTyrellMatrixID), At: matrixDay}},
	}, states[fixtures.TyrellMatrixUnsubAutomationID][channels.Email], "an opt-out of one Automation leaves Broadcasts")
	assert.Equal(t, eligibility.ChannelState{
		Destination: fixtures.TyrellMatrixConfirmedSuppressedEmail, State: eligibility.StateSuppressed,
		Suppression:  &eligibility.SuppressionFact{Reason: entsuppression.ReasonBounce, At: matrixDay},
		Confirmation: &eligibility.ConfirmationFact{Provenance: confirmation.ProvenanceDoubleOptIn, At: matrixDay},
	}, states[fixtures.TyrellMatrixConfirmedSuppressedID][channels.Email])
}

// tyrellWording is the consent wording the evidence of Tyrell's imported SMS Confirmations carries
// (fixtures/confirmations.yml).
const tyrellWording = "Text me offers from Tyrell. Reply STOP to opt out."

// A Destination both opted out of Broadcasts and suppressed reports both: the state is the
// Suppression, which comes first, and the scope stays beside it.
func TestChannelStateOfADestinationOptedOutAndSuppressed(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.TyrellID)
	moved, err := s.Unsubscribe().Update().
		Where(unsubscribe.ChannelEQ(channels.Email), unsubscribe.DestinationEQ(fixtures.TyrellMatrixUnsubBroadcastsEmail)).
		SetDestination(fixtures.TyrellMatrixSuppressedEmail).
		Save(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, moved)

	states := statesOf(t, env, fixtures.TyrellID)

	assert.Equal(t, eligibility.ChannelState{
		Destination: fixtures.TyrellMatrixSuppressedEmail, State: eligibility.StateSuppressed,
		OptOuts:     []eligibility.OptOut{{Scope: sendingsource.Broadcasts(), At: matrixDay}},
		Suppression: &eligibility.SuppressionFact{Reason: entsuppression.ReasonBounce, At: matrixDay},
	}, states[fixtures.TyrellMatrixSuppressedID][channels.Email])
}

// The time of an opt-out is when the person stopped (ADR 0154), which its consent stamp keeps,
// not when the row was written.
func TestChannelStateTellsWhenTheOptOutOccurred(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.TyrellID)
	stopped := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	_, err := unsubscribes.New().Add(t.Context(), s, unsubscribes.OptOut{
		Channel: channels.Email, Destination: fixtures.TyrellMatrixCleanEmail, Source: sendingsource.Broadcasts(),
		ContactID: fixtures.TyrellMatrixCleanID, Via: unsubscribe.ViaLink, At: consentstamps.At(stopped),
	})
	require.NoError(t, err)

	states := statesOf(t, env, fixtures.TyrellID)

	assert.Equal(t, []eligibility.OptOut{{Scope: sendingsource.Broadcasts(), At: stopped, Via: lo.ToPtr(unsubscribe.ViaLink)}},
		states[fixtures.TyrellMatrixCleanID][channels.Email].OptOuts)
}

// The time of a Confirmation is when the consent was given (ADR 0154), which its consent stamp
// keeps on email and, by the number's hash, on sms.
func TestChannelStateTellsWhenTheConfirmationWasGiven(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.TyrellID)
	given := time.Date(2025, 3, 1, 9, 30, 0, 0, time.UTC)
	for _, k := range []consentstamps.Key{
		{Channel: channels.Email, Destination: fixtures.TyrellMatrixConfirmedEmail, Source: sendingsource.Everything()},
		{Channel: channels.SMS, Destination: fixtures.TyrellMatrixConfirmedPhone, Source: sendingsource.Everything()},
	} {
		_, err := consentstamps.New().Admit(t.Context(), s, consentstamps.Observation{Key: k, Fact: consentstamps.Confirmation, Occurred: consentstamps.At(given)})
		require.NoError(t, err)
	}

	confirmed := statesOf(t, env, fixtures.TyrellID)[fixtures.TyrellMatrixConfirmedID]

	assert.Equal(t, &eligibility.ConfirmationFact{Provenance: confirmation.ProvenanceDoubleOptIn, At: given}, confirmed[channels.Email].Confirmation)
	assert.Equal(t, &eligibility.ConfirmationFact{
		Provenance: confirmation.ProvenanceImported, At: given,
		Wording: new(tyrellWording), Source: new("checkout form"), Brand: new("Tyrell"),
	}, confirmed[channels.SMS].Confirmation)
}

// A Contact whose first Binding stopped Broadcasts and whose second may receive reads as the
// second: an Audience keeps it for that one.
func TestChannelStateOnTelegramIsTheBindingThatFaresBest(t *testing.T) {
	env := testhelper.Setup(t)
	err := env.DB.Scoped(fixtures.LacunaID).Unsubscribe().UpdateOneID(fixtures.UnsubscribeLacunaStoppedID).
		SetDestination("77401").Exec(t.Context())
	require.NoError(t, err)

	states := statesOf(t, env, fixtures.LacunaID)

	assert.Equal(t, eligibility.ChannelState{Destination: "77402", State: eligibility.StateMayReceive},
		states[fixtures.ContactLacunaTwoChatsID][channels.Telegram])
}

// On Telegram a Contact is reached at its Bindings: one with two chats that may both receive reads
// as its first Binding, one whose only chat stopped Broadcasts as opted out, one without a Binding
// as no Destination.
func TestChannelStatesOnTelegram(t *testing.T) {
	env := testhelper.Setup(t)

	states := statesOf(t, env, fixtures.LacunaID)

	assert.Equal(t, eligibility.ChannelState{Destination: "77401", State: eligibility.StateMayReceive},
		states[fixtures.ContactLacunaTwoChatsID][channels.Telegram])
	stopped := eligibility.OptOut{
		Scope: sendingsource.Broadcasts(), At: time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC), Via: lo.ToPtr(unsubscribe.ViaManual),
	}
	assert.Equal(t, eligibility.ChannelState{
		Destination: "77407", State: eligibility.StateOptedOut, OptOuts: []eligibility.OptOut{stopped}, OptedOutBy: &stopped,
	}, states[fixtures.ContactLacunaStoppedID][channels.Telegram])
	assert.Equal(t, none, states[fixtures.ContactLacunaAdaID][channels.Telegram])
}

// stateOfReason is the Channel state each reason Send eligibility gives a Broadcast means, "" for
// a Destination it admits.
var stateOfReason = map[skipreason.Reason]eligibility.State{
	"":                                eligibility.StateMayReceive,
	skipreason.Suppressed:             eligibility.StateSuppressed,
	skipreason.UnsubscribedEverything: eligibility.StateOptedOut,
	skipreason.UnsubscribedSource:     eligibility.StateOptedOut,
	skipreason.Unconfirmed:            eligibility.StateNeedsConfirmation,
}

// checkedStates returns, for every Channel state with a Destination, the state the read gives
// and the state Send eligibility's point Check gives its Destination for a Broadcast.
func checkedStates(t *testing.T, env *testhelper.TestEnv, ws int64) (read, checked []string) {
	t.Helper()
	states := statesOf(t, env, ws)
	for id := range states {
		for channel, st := range states[id] {
			if st.Destination == "" {
				continue
			}
			d, err := eligibility.New().Check(t.Context(), env.DB.Scoped(ws), eligibility.CheckInput{
				Channel: channel, Destination: st.Destination, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
			})
			require.NoError(t, err)
			key := string(channel) + " " + st.Destination + " of " + strconv.FormatInt(id, 10)
			read = append(read, key+": "+string(st.State))
			checked = append(checked, key+": "+string(stateOfReason[d.Reason]))
		}
	}
	return read, checked
}

// The read agrees with Send eligibility on every case its tests hold: both confirmed opt-in
// policies, sms with its Confirmation and an opt-out kept under the number's hash, Telegram's
// Bindings, and a lifted Suppression.
func TestChannelStatesAgreeWithSendEligibility(t *testing.T) {
	env := testhelper.Setup(t)
	hashed, err := env.DB.Scoped(fixtures.TyrellID).Unsubscribe().Update().
		Where(unsubscribe.ChannelEQ(channels.SMS), unsubscribe.DestinationEQ(fixtures.TyrellMatrixUnsubEverythingPhone)).
		SetDestination(phone.Hash(fixtures.TyrellMatrixUnsubEverythingPhone)).
		Save(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, hashed)

	for name, ws := range map[string]int64{
		"gate off": fixtures.TyrellID, "gate on": fixtures.LumonID, "bindings": fixtures.LacunaID, "lifted": fixtures.AcmeID,
	} {
		read, checked := checkedStates(t, env, ws)

		assert.NotEmpty(t, read, name)
		assert.ElementsMatch(t, checked, read, name)
	}
	tyrell := statesOf(t, env, fixtures.TyrellID)
	assert.Equal(t, eligibility.StateOptedOut, tyrell[fixtures.TyrellMatrixUnsubEverythingID][channels.SMS].State,
		"an opt-out kept under the number's hash still holds")
	acme := statesOf(t, env, fixtures.AcmeID)
	assert.Equal(t, eligibility.StateMayReceive, acme[fixtures.ContactLiftedID][channels.Email].State,
		"a lifted Suppression no longer holds")
}

// countQueries counts the queries the client runs from now on.
func countQueries(env *testhelper.TestEnv) *atomic.Int64 {
	var n atomic.Int64
	env.DB.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			n.Add(1)
			return next.Query(ctx, q)
		})
	}))
	return &n
}

// The read is set-based: a page of many Contacts costs the queries one Contact costs.
func TestChannelStatesReadInAFixedNumberOfQueries(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.LacunaID)
	contacts, err := s.Contact().Query().Order(ent.Asc(contact.FieldID)).All(t.Context())
	require.NoError(t, err)
	contactIDs := lo.Map(contacts, func(c *ent.Contact, _ int) int64 { return c.ID })
	require.Equal(t, []int64{
		fixtures.ContactLacunaAdaID, fixtures.ContactLacunaBeaID, fixtures.ContactLacunaCydID, fixtures.ContactLacunaDotID,
		fixtures.ContactLacunaUnconfirmedID, fixtures.ContactLacunaSuppressedID, fixtures.ContactLacunaTwoChatsID,
		fixtures.ContactLacunaBenID, fixtures.ContactLacunaEveID, fixtures.ContactLacunaFayID, fixtures.ContactLacunaOtherBotID,
		fixtures.ContactLacunaStoppedID, fixtures.ContactLacunaTwoBotsID, fixtures.ContactLacunaBotlessStopID,
	}, contactIDs, "a page of many Contacts")
	n := countQueries(env)

	_, err = eligibility.New().ChannelStates(t.Context(), s, contacts[:1])
	require.NoError(t, err)
	one := n.Swap(0)
	_, err = eligibility.New().ChannelStates(t.Context(), s, contacts)
	require.NoError(t, err)
	many := n.Load()

	assert.Positive(t, one)
	assert.Equal(t, one, many)
}
