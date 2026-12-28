package providerlimit_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/dailylimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// The Connections the fixture Integrations of Acme send through (fixtures/integrations.yml).
const (
	acmeDefaultConnection = 31000000
	acmeSesConnection     = 31000001
)

// reads are the limits read at the wall clock.
var reads = providerlimit.New(nil, time.Now)

func TestEffectiveOfReportsTheLimitSetAndItsSource(t *testing.T) {
	perSecond, perDay := 14, 50000

	none := providerlimit.EffectiveOf(integ(ent.Connection{}, ent.ConnectionProviderState{}))
	assert.True(t, none.Unlimited())
	assert.Nil(t, none.PerSecond.Limit)
	assert.Empty(t, none.PerSecond.Source, "no ceiling has no source")

	both := providerlimit.EffectiveOf(integ(ent.Connection{MaxPerSecond: &perSecond, MaxPerDay: &perDay}, ent.ConnectionProviderState{}))
	assert.False(t, both.Unlimited())
	assert.Equal(t, providerlimit.Value{Limit: &perSecond, Source: providerlimit.SourceManual}, both.PerSecond)
	assert.Equal(t, providerlimit.Value{Limit: &perDay, Source: providerlimit.SourceManual}, both.PerDay)
	assert.Equal(t, providerlimit.Limits{PerSecond: &perSecond, PerDay: &perDay}, both.Limits())

	onlyDay := providerlimit.EffectiveOf(integ(ent.Connection{MaxPerDay: &perDay}, ent.ConnectionProviderState{}))
	assert.False(t, onlyDay.Unlimited(), "one ceiling is enough to be limited")

	assert.True(t, providerlimit.EffectiveOf(&ent.Integration{Edges: ent.IntegrationEdges{ProviderState: &ent.IntegrationProviderState{}}}).Unlimited(), "a sender with no Connection has no ceiling of its own")
}

func TestEffectiveOfTakesTheLowestOfManualAndProviderValues(t *testing.T) {
	cases := []struct {
		name             string
		manual, provider *int
		want             providerlimit.Value
	}{
		{"neither", nil, nil, providerlimit.Value{}},
		{"provider only", nil, new(14), providerlimit.Value{Limit: new(14), Source: providerlimit.SourceProvider}},
		{"manual only", new(5), nil, providerlimit.Value{Limit: new(5), Source: providerlimit.SourceManual}},
		{"manual is lower", new(5), new(14), providerlimit.Value{Limit: new(5), Source: providerlimit.SourceManual}},
		{"provider is lower", new(50), new(14), providerlimit.Value{Limit: new(14), Source: providerlimit.SourceProvider}},
		{"manual wins a tie", new(14), new(14), providerlimit.Value{Limit: new(14), Source: providerlimit.SourceManual}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := providerlimit.EffectiveOf(integ(ent.Connection{MaxPerSecond: c.manual, MaxPerDay: c.manual},
				ent.ConnectionProviderState{ProviderMaxPerSecond: c.provider, ProviderMaxPerDay: c.provider}))
			assert.Equal(t, c.want, got.PerSecond)
			assert.Equal(t, c.want, got.PerDay)
		})
	}
}

func TestStandingOfReportsAnUnavailableProviderQuota(t *testing.T) {
	assert.False(t, providerlimit.StandingOfSender(integ(ent.Connection{}, ent.ConnectionProviderState{})).QuotaUnavailable)
	assert.True(t, providerlimit.StandingOfSender(integ(ent.Connection{}, ent.ConnectionProviderState{ProviderQuotaFailedAt: new(time.Now())})).QuotaUnavailable)
}

func TestStandingOfReportsTheAccountStanding(t *testing.T) {
	assert.Equal(t, providers.EnforcementNone, providerlimit.StandingOfSender(integ(ent.Connection{}, ent.ConnectionProviderState{})).Enforcement)
	stopped := providers.EnforcementShutdown
	standing := providerlimit.StandingOfSender(integ(ent.Connection{}, ent.ConnectionProviderState{ProviderEnforcement: &stopped, ProviderSandbox: true}))
	assert.Equal(t, providers.EnforcementShutdown, standing.Enforcement)
	assert.True(t, standing.Sandbox)
}

// The account's standing is the Connection's: every Integration through it reads the same one.
func TestStandingIsTheConnectionsAndEverySenderThroughItReadsIt(t *testing.T) {
	stopped := providers.EnforcementShutdown
	connection := &ent.Connection{ID: 1, Edges: ent.ConnectionEdges{ProviderState: &ent.ConnectionProviderState{ProviderEnforcement: &stopped}}}
	first := &ent.Integration{ID: 1, ConnectionID: new(int64(1)), Edges: ent.IntegrationEdges{Connection: connection}}
	second := &ent.Integration{ID: 2, ConnectionID: new(int64(1)), Edges: ent.IntegrationEdges{Connection: connection}}

	assert.Equal(t, holdreason.ProviderStopped, providerlimit.StandingOfSender(first).Hold())
	assert.Equal(t, holdreason.ProviderStopped, providerlimit.StandingOfSender(second).Hold())
	assert.Equal(t, providerlimit.StandingOf(connection), providerlimit.StandingOfSender(first))
}

func TestHoldIsTheStopBeforeTheRefusal(t *testing.T) {
	stopped, probation, refused := providers.EnforcementShutdown, providers.EnforcementProbation, time.Now()
	hold := func(state ent.ConnectionProviderState) holdreason.Reason {
		return providerlimit.StandingOfSender(integ(ent.Connection{}, state)).Hold()
	}

	assert.Equal(t, holdreason.ProviderStopped, hold(ent.ConnectionProviderState{ProviderEnforcement: &stopped, ProviderRefusedAt: &refused}))
	assert.Equal(t, holdreason.ProviderStopped, hold(ent.ConnectionProviderState{ProviderEnforcement: &stopped}))
	assert.Equal(t, holdreason.ProviderRefused, hold(ent.ConnectionProviderState{ProviderRefusedAt: &refused}))
	assert.Empty(t, hold(ent.ConnectionProviderState{ProviderEnforcement: &probation}), "probation still sends")
	assert.Empty(t, hold(ent.ConnectionProviderState{ProviderSandbox: true}), "so does the sandbox")
	assert.Empty(t, hold(ent.ConnectionProviderState{}))
}

func TestUsageCountsSentMessagesPerConnectionOverTheLastDay(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	got, err := reads.Usage(ctx, env.DB.Scoped(fixtures.AcmeID))
	require.NoError(t, err)
	assert.Equal(t, map[int64]int{
		acmeDefaultConnection: 2, // the third send is 30 hours old
		acmeSesConnection:     1,
	}, got, "the pending, unstamped and Globex rows do not count")
}

func TestWarningsListsWhatIsWorthFlaggedInAStableOrder(t *testing.T) {
	limited := providerlimit.Value{Limit: new(5), Source: providerlimit.SourceManual}
	tests := []struct {
		name string
		eff  providerlimit.Effective
		want []providerlimit.Warning
	}{
		{"nothing to flag", providerlimit.Effective{PerSecond: limited}, []providerlimit.Warning{}},
		{"no ceiling at all", providerlimit.Effective{}, []providerlimit.Warning{providerlimit.WarningUnlimited}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.eff.Warnings()

			assert.Equal(t, tc.want, got)
		})
	}
}

// What is worth flagging about an account is the Connection's, in a stable order.
func TestStandingWarningsListWhatIsWorthFlaggedInAStableOrder(t *testing.T) {
	tests := []struct {
		name     string
		standing providerlimit.Standing
		want     []providerlimit.StandingWarning
	}{
		{"nothing to flag", providerlimit.Standing{}, []providerlimit.StandingWarning{}},
		{"provider quota unreadable", providerlimit.Standing{QuotaUnavailable: true}, []providerlimit.StandingWarning{providerlimit.WarningProviderQuotaUnavailable}},
		{"account stopped", providerlimit.Standing{Enforcement: providers.EnforcementShutdown}, []providerlimit.StandingWarning{providerlimit.WarningProviderStopped}},
		{"account on probation", providerlimit.Standing{Enforcement: providers.EnforcementProbation}, []providerlimit.StandingWarning{providerlimit.WarningProviderProbation}},
		{"account in the sandbox", providerlimit.Standing{Sandbox: true}, []providerlimit.StandingWarning{providerlimit.WarningProviderSandbox}},
		{"all", providerlimit.Standing{QuotaUnavailable: true, Enforcement: providers.EnforcementShutdown, Sandbox: true}, []providerlimit.StandingWarning{
			providerlimit.WarningProviderQuotaUnavailable, providerlimit.WarningProviderStopped, providerlimit.WarningProviderSandbox,
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.standing.Warnings())
		})
	}
}

func TestStatusOfIsTheEffectiveLimitsOfAConnection(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.DomQuotasID)
	ctx := t.Context()

	rows, err := s.Connection().Query().WithProviderState().All(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, rows)

	for _, row := range rows {
		got := providerlimit.StatusOf(row, 0)
		eff := providerlimit.EffectiveOfConnection(row)
		assert.Equal(t, providerlimit.Status{PerSecond: eff.PerSecond, PerDay: eff.PerDay, Warnings: eff.Warnings()}, got)
		for _, v := range []providerlimit.Value{got.PerSecond, got.PerDay} {
			assert.Equal(t, v.Limit == nil, v.Source == "", "a limit has a source exactly when it is set")
		}
	}
	both, err := s.Integration().Query().Where(integration.ID(fixtures.IntegrationQuotasBothID)).Only(ctx)
	require.NoError(t, err)
	connection, err := s.Connection().Query().Where(entconnection.ID(*both.ConnectionID)).WithProviderState().Only(ctx)
	require.NoError(t, err)
	status := providerlimit.StatusOf(connection, 0)
	assert.Equal(t, providerlimit.Value{Limit: new(5), Source: providerlimit.SourceManual}, status.PerSecond)
	assert.Equal(t, providerlimit.Value{Limit: new(1000), Source: providerlimit.SourceManual}, status.PerDay)
}

// The window is the 24 hours before now: the default Integration's oldest send counts until 24 hours
// after it went out and no longer after.
func TestUsageCountsOverTheLast24HoursExactly(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	oldest, err := s.OutboundMessage().Query().
		Where(
			outboundmessage.IntegrationIDEQ(fixtures.IntegrationAcmeDefaultID),
			outboundmessage.DeliveryStateEQ(deliverystate.Sent),
			outboundmessage.SentAtNotNil(),
		).
		Order(ent.Asc(outboundmessage.FieldSentAt)).
		First(ctx)
	require.NoError(t, err)

	inside, err := providerlimit.New(nil, func() time.Time { return oldest.SentAt.Add(23*time.Hour + 30*time.Minute) }).Usage(ctx, s)
	require.NoError(t, err)
	outside, err := providerlimit.New(nil, func() time.Time { return oldest.SentAt.Add(24*time.Hour + 30*time.Minute) }).Usage(ctx, s)
	require.NoError(t, err)

	countedInside, countedOutside := inside[acmeDefaultConnection], outside[acmeDefaultConnection]
	assert.Equal(t, countedOutside+1, countedInside, "the oldest send drops out once it is more than 24 hours old")
}

// What the rows count is what the Broadcasts go out under: a Send cap of 100 a day lets 90 of theirs out.
// A Workspace that never sent under its Send cap has nothing counted.
func TestTheQueueCountsWhatWentOutUnderTheLimits(t *testing.T) {
	env := testhelper.Setup(t)
	now := env.FixturesNow()
	hour := now.Truncate(time.Hour)

	// Each Workspace has sent what its name gives (fixtures/send_cap_limiters.yml).
	for name, tc := range map[string]struct {
		workspace int64
		n         int
		want      time.Time
	}{
		"nothing sent, within the part":         {fixtures.DomDrainFullID, 90, now},
		"nothing sent, beyond the part":         {fixtures.DomDrainFullID, 91, hour.Add(25 * time.Hour)},
		"75 sent three hours ago, within":       {fixtures.DomDrainQuarterID, 15, now},
		"75 sent three hours ago, beyond":       {fixtures.DomDrainQuarterID, 16, hour.Add(22 * time.Hour)},
		"150 sent just now":                     {fixtures.DomDrainDebtID, 1, hour.Add(25 * time.Hour)},
		"100 sent two days ago no longer count": {fixtures.DomDrainIdleID, 90, now},
		"no row":                                {fixtures.TyrellID, 90, now},
	} {
		queue, err := reads.Queue(t.Context(), env.DB.Scoped(tc.workspace), providerlimit.Reservation{SendCap: new(100)}, providerlimit.Elsewhere{})

		require.NoError(t, err, name)
		assert.WithinDuration(t, tc.want, queue.Last(now, now, dailylimit.Batch{Messages: tc.n}).At, time.Millisecond, name)
	}
}

// The messages of the Workspace's other accounts draw from its Send cap, and those of the same Connection
// from its Provider limit too.
func TestTheQueueCountsTheOtherAccountsUnderTheLimitsTheyShare(t *testing.T) {
	env := testhelper.Setup(t)
	limits := providerlimit.Reservation{ConnectionID: fixtures.ConnectionAcmeVonageID, Limits: providerlimit.Limits{PerDay: new(100)}, SendCap: new(100)}

	queue, err := reads.Queue(t.Context(), env.DB.Scoped(fixtures.DomDrainFullID), limits, providerlimit.Elsewhere{
		SendCap: []dailylimit.Batch{{Messages: 7}}, Connection: []dailylimit.Batch{{Messages: 2}},
	})

	require.NoError(t, err)
	assert.Equal(t, []dailylimit.Ceiling{
		{PerDay: 100, Sent: dailylimit.Sent{}, Cause: deferralcause.SendCap, Elsewhere: []dailylimit.Batch{{Messages: 7}}},
		{PerDay: 100, Cause: deferralcause.ProviderLimit, Elsewhere: []dailylimit.Batch{{Messages: 2}}},
	}, queue.Ceilings)
}

// integ is an Integration sending through the Connection set (its Provider limit), read with state
// as its provider state (ADR 0327).
func integ(set ent.Connection, state ent.ConnectionProviderState) *ent.Integration {
	set.ID = 1
	set.Edges.ProviderState = &state
	return &ent.Integration{ConnectionID: new(int64(1)), Edges: ent.IntegrationEdges{
		Connection: &set, ProviderState: &ent.IntegrationProviderState{},
	}}
}

// A Member should look at an account that holds its senders or that its provider reviews or keeps in a
// sandbox; a quota that could not be read stops nothing.
func TestAStandingNeedsAttentionForWhatTheProviderSaysOfTheAccount(t *testing.T) {
	refused := time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)

	assert.False(t, providerlimit.Standing{}.NeedsAttention())
	assert.False(t, providerlimit.Standing{QuotaUnavailable: true, QuotaFailedAt: &refused}.NeedsAttention())
	assert.True(t, providerlimit.Standing{SettingsFault: providers.SettingsUnreadable}.NeedsAttention())
	assert.True(t, providerlimit.Standing{Enforcement: providers.EnforcementShutdown}.NeedsAttention())
	assert.True(t, providerlimit.Standing{RefusedAt: &refused}.NeedsAttention())
	assert.True(t, providerlimit.Standing{Enforcement: providers.EnforcementProbation}.NeedsAttention())
	assert.True(t, providerlimit.Standing{Sandbox: true}.NeedsAttention())
}

func TestHoldOfHoldsOnTheConnectionsStandingElseOnTheIntegrationsRefusal(t *testing.T) {
	refused := new(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	cases := []struct {
		name       string
		connection ent.ConnectionProviderState
		sender     ent.IntegrationProviderState
		want       holdreason.Reason
	}{
		{"neither", ent.ConnectionProviderState{}, ent.IntegrationProviderState{}, ""},
		{"the Integration alone is refused", ent.ConnectionProviderState{}, ent.IntegrationProviderState{ProviderRefusedAt: refused}, holdreason.ProviderRefused},
		{"the Connection is refused", ent.ConnectionProviderState{ProviderRefusedAt: refused}, ent.IntegrationProviderState{}, holdreason.ProviderRefused},
		{"the Connection's standing comes first", ent.ConnectionProviderState{SettingsFault: new(providers.SettingsInvalid)}, ent.IntegrationProviderState{ProviderRefusedAt: refused}, holdreason.SettingsUnusable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sender := integ(ent.Connection{}, c.connection)
			sender.Edges.ProviderState = &c.sender

			assert.Equal(t, c.want, providerlimit.HoldOf(sender))
		})
	}
}
