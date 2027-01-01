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
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// everyState is every Channel state, as the contract lists them.
var everyState = lo.Map(conditiontree.ChannelStates, func(st conditiontree.ChannelState, _ int) eligibility.State {
	return eligibility.State(st)
})

// selected is the ids of the Workspace's Contacts p keeps, in order.
func selected(t *testing.T, env *testhelper.TestEnv, ws int64, p func(*ent.ContactQuery) *ent.ContactQuery) []int64 {
	t.Helper()
	ids, err := p(scoped.New(env.DB, ws).Contact().Query()).Order(ent.Asc(contact.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// readAs is the ids of the Contacts the batch read gives the state on the Channel, in order.
func readAs(states map[int64]eligibility.ContactStates, ch channels.Channel, st eligibility.State) []int64 {
	ids := lo.Filter(slices.Sorted(maps.Keys(states)), func(id int64, _ int) bool { return states[id][ch].State == st })
	return ids
}

// A test of a state selects exactly the Contacts the batch read gives that state, and its negation
// every other one, on every Channel: the Vantage matrix, the verified address rule off and on, with
// each of its cases (Confirming), Telegram's Bindings, and a lifted Suppression.
func TestAStateTestSelectsTheContactsTheReadGivesTheState(t *testing.T) {
	env := testhelper.Setup(t)

	for _, ws := range []int64{fixtures.VantageID, fixtures.TyrellID, fixtures.LumonID, fixtures.ConfirmingID, fixtures.LacunaID, fixtures.AcmeID} {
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

// A Contact reads as the Binding that fares best, in the order may receive, opted out, suppressed,
// whichever Binding was made first. Each of the Chats Workspace's Contacts has two chats, the first
// made before the second, in the state its name gives.
func TestTheBindingThatFaresBestIsTheOneMayReceiveThenOptedOutThenSuppressed(t *testing.T) {
	env := testhelper.Setup(t)
	states := statesOf(t, env, fixtures.DomChatsID)

	for name, tc := range map[string]struct {
		contact int64
		want    eligibility.ChannelState
	}{
		"suppressed then may receive": {fixtures.ChatsSuppressedFreeID, eligibility.ChannelState{Destination: "95002", State: eligibility.StateMayReceive}},
		"suppressed then opted out":   {fixtures.ChatsSuppressedStoppedID, eligibility.ChannelState{Destination: "95004", State: eligibility.StateOptedOut}},
		"opted out then suppressed":   {fixtures.ChatsStoppedSuppressedID, eligibility.ChannelState{Destination: "95005", State: eligibility.StateOptedOut}},
		"suppressed both":             {fixtures.ChatsSuppressedBothID, eligibility.ChannelState{Destination: "95007", State: eligibility.StateSuppressed}},
		"opted out then may receive":  {fixtures.ChatsStoppedFreeID, eligibility.ChannelState{Destination: "95010", State: eligibility.StateMayReceive}},
	} {
		t.Run(name, func(t *testing.T) {
			got := states[tc.contact][channels.Telegram]

			assert.Equal(t, tc.want.Destination, got.Destination)
			assert.Equal(t, tc.want.State, got.State)
		})
	}
}
