package eligibility_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/conditiontree"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// everyState is every Channel state, as the contract lists them.
var everyState = lo.Map(conditiontree.ChannelStates, func(st conditiontree.ChannelState, _ int) eligibility.State {
	return eligibility.State(st)
})

// selected is the ids of the Workspace's Contacts p keeps, in order.
func selected(t *testing.T, env *testhelper.TestEnv, ws int64, p func(*ent.ContactQuery) *ent.ContactQuery) []int64 {
	t.Helper()
	ids, err := p(env.DB.Scoped(ws).Contact().Query()).Order(ent.Asc(contact.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// readAs is the ids of the Contacts the batch read gives the state on the Channel, in order.
func readAs(states map[int64]eligibility.ContactStates, ch channels.Channel, st eligibility.State) []int64 {
	ids := lo.Filter(slices.Sorted(maps.Keys(states)), func(id int64, _ int) bool { return states[id][ch].State == st })
	return ids
}

// A test of a state selects exactly the Contacts the batch read gives that state, and its negation
// every other one, on every Channel: the Vantage matrix, both confirmed opt-in policies, Telegram's
// Bindings, and a lifted Suppression.
func TestAStateTestSelectsTheContactsTheReadGivesTheState(t *testing.T) {
	env := testhelper.Setup(t)

	for _, ws := range []int64{fixtures.VantageID, fixtures.TyrellID, fixtures.LumonID, fixtures.LacunaID, fixtures.AcmeID} {
		states := statesOf(t, env, ws)
		for _, ch := range channels.All() {
			for _, st := range everyState {
				is := selected(t, env, ws, func(q *ent.ContactQuery) *ent.ContactQuery { return q.Where(eligibility.StateIn(ch, st)) })
				isNot := selected(t, env, ws, func(q *ent.ContactQuery) *ent.ContactQuery {
					return q.Where(contact.Not(eligibility.StateIn(ch, st)))
				})

				want := readAs(states, ch, st)
				assert.ElementsMatch(t, want, is, "%d %s is %s", ws, ch, st)
				assert.ElementsMatch(t, lo.Without(slices.Sorted(maps.Keys(states)), want...), isNot, "%d %s isNot %s", ws, ch, st)
			}
		}
	}
}

// No state at all keeps nobody, and its negation keeps everybody.
func TestATestOfNoStateKeepsNobody(t *testing.T) {
	env := testhelper.Setup(t)
	everybody := selected(t, env, fixtures.VantageID, func(q *ent.ContactQuery) *ent.ContactQuery { return q })
	require.NotEmpty(t, everybody)

	for _, ch := range channels.All() {
		is := selected(t, env, fixtures.VantageID, func(q *ent.ContactQuery) *ent.ContactQuery { return q.Where(eligibility.StateIn(ch)) })
		isNot := selected(t, env, fixtures.VantageID, func(q *ent.ContactQuery) *ent.ContactQuery {
			return q.Where(contact.Not(eligibility.StateIn(ch)))
		})

		assert.Empty(t, is, ch)
		assert.Equal(t, everybody, isNot, ch)
	}
}

// A Channel the model does not know reaches nobody: every Contact is StateNone on it.
func TestEveryContactIsWithoutADestinationOnAChannelNoneKnows(t *testing.T) {
	env := testhelper.Setup(t)
	everybody := selected(t, env, fixtures.VantageID, func(q *ent.ContactQuery) *ent.ContactQuery { return q })
	require.NotEmpty(t, everybody)
	unknown := channels.Channel("fax")

	isNone := selected(t, env, fixtures.VantageID, func(q *ent.ContactQuery) *ent.ContactQuery {
		return q.Where(eligibility.StateIn(unknown, eligibility.StateNone))
	})
	isOther := selected(t, env, fixtures.VantageID, func(q *ent.ContactQuery) *ent.ContactQuery {
		return q.Where(eligibility.StateIn(unknown, eligibility.StateMayReceive, eligibility.StateOptedOut, eligibility.StateSuppressed))
	})

	assert.Equal(t, everybody, isNone)
	assert.Empty(t, isOther)
}

// suppressChat is a Suppression of the Telegram chat's destination.
func suppressChat(t *testing.T, env *testhelper.TestEnv, destination string) {
	t.Helper()
	// test writes: a Suppression of a chat no fixture suppresses.
	err := env.DB.Scoped(fixtures.LacunaID).Suppression().Create().
		SetChannel(channels.Telegram).SetDestination(destination).SetReason(entsuppression.ReasonManual).Exec(t.Context())
	require.NoError(t, err)
}

// optOutOfChat moves Lacuna's opt-out of Broadcasts onto the Telegram chat's destination.
func optOutOfChat(t *testing.T, env *testhelper.TestEnv, destination string) {
	t.Helper()
	err := env.DB.Scoped(fixtures.LacunaID).Unsubscribe().UpdateOneID(fixtures.UnsubscribeLacunaStoppedID).
		SetDestination(destination).Exec(t.Context())
	require.NoError(t, err)
}

// A Contact reads as the Binding that fares best, in the order may receive, opted out, suppressed,
// whichever Binding was made first. Lacuna's Contact with two chats has 77401 made first, then 77402.
func TestTheBindingThatFaresBestIsTheOneMayReceiveThenOptedOutThenSuppressed(t *testing.T) {
	for name, tc := range map[string]struct {
		suppressed []string
		optedOut   []string
		want       eligibility.ChannelState
	}{
		"suppressed then may receive": {[]string{"77401"}, nil, eligibility.ChannelState{Destination: "77402", State: eligibility.StateMayReceive}},
		"suppressed then opted out":   {[]string{"77401"}, []string{"77402"}, eligibility.ChannelState{Destination: "77402", State: eligibility.StateOptedOut}},
		"opted out then suppressed":   {[]string{"77402"}, []string{"77401"}, eligibility.ChannelState{Destination: "77401", State: eligibility.StateOptedOut}},
		"suppressed both":             {[]string{"77401", "77402"}, nil, eligibility.ChannelState{Destination: "77401", State: eligibility.StateSuppressed}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			for _, chat := range tc.suppressed {
				suppressChat(t, env, chat)
			}
			for _, chat := range tc.optedOut {
				optOutOfChat(t, env, chat)
			}

			got := statesOf(t, env, fixtures.LacunaID)[fixtures.ContactLacunaTwoChatsID][channels.Telegram]

			assert.Equal(t, tc.want.Destination, got.Destination)
			assert.Equal(t, tc.want.State, got.State)
		})
	}
}
