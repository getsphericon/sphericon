package orders_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/controlgroupperiod"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Control group report (ADR 0163) over Holdout's 2,000 Contacts.

// holdout is Holdout's scope, acting as the system.
func holdout(env *testhelper.TestEnv) *ent.Scoped {
	return env.Bus.Act(env.DB.Scoped(fixtures.HoldoutID), events.Actor{Kind: events.ActorSystem})
}

// setControlGroup changes Holdout's Control group through its settings, on the revision it reads.
func setControlGroup(t *testing.T, env *testhelper.TestEnv, in workspaces.SetControlGroupInput) {
	t.Helper()
	m := testhelper.Module[*workspaces.Module](env)
	read, err := m.ControlGroup(t.Context(), holdout(env))
	require.NoError(t, err)
	in.Revision = new(read.Revision)
	// test writes: the Control group setting is the operation under test of the callers: each turns the group on at a share, or resets it, and asserts the group that draw makes
	_, err = m.SetControlGroup(t.Context(), holdout(env), in)
	require.NoError(t, err)
}

// periodStarts are the start of each period of the report, in its order.
func periodStarts(periods []orders.ControlGroupPeriod) []time.Time {
	return lo.Map(periods, func(p orders.ControlGroupPeriod, _ int) time.Time { return p.StartedAt.UTC() })
}

func report(t *testing.T, env *testhelper.TestEnv) []orders.ControlGroupPeriod {
	t.Helper()
	got, err := testhelper.Module[*orders.Revenues](env).ControlGroupReport(t.Context(), holdout(env))
	require.NoError(t, err)
	return got
}

// The March period's figures, worked out by hand: 185 Contacts in the group, 1,815 outside it; a
// net 1,300 cents and 2 Orders by 2 Contacts in the group, 5,000 cents and 3 Orders by 2 outside.
// The Order before the period and the one in EUR count nowhere.
func TestTheReportComparesThePeriodsGroupsByHand(t *testing.T) {
	env := testhelper.Setup(t)

	periods := report(t, env)

	starts := periodStarts(periods)
	require.Equal(t, []time.Time{time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)}, starts)
	march := periods[0]
	assert.Equal(t, 10, march.Share)
	assert.Equal(t, "USD", lo.FromPtr(march.Currency))
	assert.Equal(t, 185, march.ControlGroupContacts)
	assert.Equal(t, 1815, march.RestContacts)
	assert.InDelta(t, 1300.0/185, march.RevenuePerContact.ControlGroup, 1e-9)
	assert.InDelta(t, 5000.0/1815, march.RevenuePerContact.Rest, 1e-9)
	assert.InDelta(t, 5000.0/1815-1300.0/185, march.RevenuePerContact.Difference, 1e-9)
	assert.InDelta(t, 2.0/185, march.OrdersPerContact.ControlGroup, 1e-9)
	assert.InDelta(t, 3.0/1815, march.OrdersPerContact.Rest, 1e-9)
	assert.InDelta(t, 2.0/185, march.OrderingShare.ControlGroup, 1e-9)
	assert.InDelta(t, 2.0/1815, march.OrderingShare.Rest, 1e-9)
	assert.NotNil(t, march.RevenuePerContact.Lower)
}

// Turned on at 5%, the group holds about 5% of the Contacts, the same ones however often it is
// read: 100 expected of 2,000, and 60 to 140 is ±4 standard deviations of a random draw.
func TestTheControlGroupHoldsAboutItsShareAndKeepsIt(t *testing.T) {
	env := testhelper.Setup(t)
	setControlGroup(t, env, workspaces.SetControlGroupInput{Enabled: new(true), Share: new(5)})

	first := report(t, env)[0]
	again := report(t, env)[0]

	assert.Nil(t, first.EndedAt, "the new period runs")
	assert.Equal(t, 2000, first.ControlGroupContacts+first.RestContacts)
	assert.GreaterOrEqual(t, first.ControlGroupContacts, 60)
	assert.LessOrEqual(t, first.ControlGroupContacts, 140)
	assert.Equal(t, first.ControlGroupContacts, again.ControlGroupContacts)
}

// A reset draws another group and starts a new period; the earlier one keeps its own report.
func TestAResetDrawsAnotherGroupAndKeepsTheEarlierPeriod(t *testing.T) {
	env := testhelper.Setup(t)
	setControlGroup(t, env, workspaces.SetControlGroupInput{Enabled: new(true), Share: new(5)})
	setControlGroup(t, env, workspaces.SetControlGroupInput{Reset: true})

	periods := report(t, env)
	rows, err := holdout(env).ControlGroupPeriod().Query().
		Where(controlgroupperiod.IDNEQ(fixtures.ControlGroupPeriodHoldoutMarchID)).
		Order(ent.Asc(controlgroupperiod.FieldID)).All(t.Context())
	require.NoError(t, err)
	before := members(t, env, rows[0])
	after := members(t, env, rows[1])

	starts := periodStarts(periods)
	require.Equal(t, []time.Time{rows[1].StartedAt.UTC(), rows[0].StartedAt.UTC(), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)}, starts,
		"the new period, the one the reset ended and March")
	assert.Nil(t, periods[0].EndedAt, "the new period runs")
	assert.NotNil(t, periods[1].EndedAt, "the reset ended the one before")
	assert.Equal(t, 185, periods[2].ControlGroupContacts, "March keeps its figures")
	assert.NotEqual(t, before, after, "a new salt draws another group")
}

// A Contact created while the group runs falls on its side at once: no list is kept to add it to,
// and the report counts it straight away. Controlled's period runs from its fixtures.
func TestANewContactFallsOnItsSideAtOnce(t *testing.T) {
	env := testhelper.Setup(t)
	controlled := env.Bus.Act(env.DB.Scoped(fixtures.ControlledID), events.Actor{Kind: events.ActorSystem})
	periods := func() []orders.ControlGroupPeriod {
		got, err := testhelper.Module[*orders.Revenues](env).ControlGroupReport(t.Context(), controlled)
		require.NoError(t, err)
		return got
	}
	before := periods()[0]

	// test writes: the new Contact is the operation under test: it must fall on its side of the Control group at once
	_, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ControlledID, apitokens.ScopeContactsWrite)).
		ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
			Contacts: []externalapi.UpsertContactInput{{Email: externalapi.NewOptNilEmailAddress("newcomer@controlled.example.com")}},
		}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	after := periods()[0]
	assert.Equal(t, before.ControlGroupContacts+before.RestContacts+1, after.ControlGroupContacts+after.RestContacts)
}

// members is the ids of Holdout's Contacts the period draws.
func members(t *testing.T, env *testhelper.TestEnv, p *ent.ControlGroupPeriod) []int64 {
	t.Helper()
	ids, err := holdout(env).Contact().Query().Where(eligibility.ControlGroupOf(p.Salt, p.Share)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}
