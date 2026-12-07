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
	ids := lo.Filter(slices.Sorted(maps.Keys(states)), func(id int64, _ int) bool { return states[id].On(ch).State == st })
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
