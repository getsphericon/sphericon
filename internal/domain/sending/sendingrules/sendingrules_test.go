package sendingrules_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingrules"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/calendar/window"
)

// newWorkspace creates a Workspace as the sign-up does.
func newWorkspace(t *testing.T, env *testhelper.TestEnv) *ent.Workspace {
	t.Helper()
	var ws *ent.Workspace
	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		var err error
		// test writes: the Workspace's creation is what the test starts from
		ws, err = testhelper.Module[*workspaces.Module](env).CreateIn(t.Context(), tx, workspaces.NewWorkspace{Name: "Fresh", OrganizationID: fixtures.AcmeOrganizationID})
		return err
	})
	require.NoError(t, err)
	return ws
}

// A new Workspace writes no cap or window row: it sends under the ADR 0137 and ADR 0134 defaults
// without them.
func TestANewWorkspaceWritesNoCapOrWindowRow(t *testing.T) {
	env := testhelper.Setup(t)
	ws := newWorkspace(t, env)
	s := scoped.New(env.DB, ws.ID)

	caps, err := s.FrequencyCap().Query().All(t.Context())
	require.NoError(t, err)
	windows, err := s.SendingWindow().Query().All(t.Context())
	require.NoError(t, err)

	assert.Empty(t, caps)
	assert.Empty(t, windows)
}

// openEveryDay is a window open from start to end minutes of every day, Monday first.
func openEveryDay(start, end int) []window.OpenHours {
	days := []localcalendar.Weekday{
		localcalendar.Monday, localcalendar.Tuesday, localcalendar.Wednesday, localcalendar.Thursday,
		localcalendar.Friday, localcalendar.Saturday, localcalendar.Sunday,
	}
	hours := make([]window.OpenHours, 0, len(days))
	for _, day := range days {
		hours = append(hours, window.OpenHours{Day: day, StartMinute: start, EndMinute: end})
	}
	return hours
}

// A Workspace with no row reads and sends under the defaults: three texts a day, from 8:00 to 20:00 local.
func TestAWorkspaceWithNoRowsReadsAndSendsUnderTheDefaults(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.DomNoSendingRulesID)

	rules, err := testhelper.Module[*sendingrules.Module](env).Rules(t.Context(), s)
	require.NoError(t, err)
	rule, err := sendingwindow.New().Rule(t.Context(), s, channels.SMS)
	require.NoError(t, err)
	// 2027-01-15 is a Friday; Boston is five hours behind UTC then.
	day := time.Date(2027, time.January, 15, 15, 0, 0, 0, time.UTC)
	noon, err := rule.Judge("+16175550142", nil, day)
	require.NoError(t, err)
	night, err := rule.Judge("+16175550142", nil, day.Add(-9*time.Hour))
	require.NoError(t, err)

	assert.Equal(t, []frequencycap.Setting{{Channel: channels.SMS, MaxMessages: new(3), PeriodMinutes: new(24 * 60)}}, rules.FrequencyCaps)
	assert.Equal(t, []sendingwindow.Setting{
		{Channel: channels.SMS, Hours: openEveryDay(8*60, 20*60)},
		{Channel: channels.WhatsApp, Hours: openEveryDay(8*60, 20*60)},
	}, rules.SendingWindows)
	assert.True(t, noon.Open, "the default window is open at 10:00 local")
	assert.False(t, night.Open, "and closed at 1:00 local")
}

// A replacement that leaves a Channel with a default out lifts that default there: the cap and the
// window it left out are gone, as they were before the defaults, not given back.
func TestAReplacementThatLeavesAChannelOutLiftsItsDefault(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.DomNoSendingRulesID)
	module := testhelper.Module[*sendingrules.Module](env)
	read, err := module.Rules(t.Context(), s)
	require.NoError(t, err)

	rules, err := module.Replace(t.Context(), s, sendingrules.ReplaceInput{Revision: &read.Revision})
	require.NoError(t, err)
	rule, err := sendingwindow.New().Rule(t.Context(), s, channels.SMS)
	require.NoError(t, err)
	// 2027-01-15 is a Friday; Boston is five hours behind UTC then: 1:00 local.
	night, err := rule.Judge("+16175550142", nil, time.Date(2027, time.January, 15, 6, 0, 0, 0, time.UTC))
	require.NoError(t, err)

	assert.Equal(t, []frequencycap.Setting{{Channel: channels.SMS}}, rules.FrequencyCaps)
	assert.Equal(t, []sendingwindow.Setting{
		{Channel: channels.SMS, Hours: openEveryDay(0, 24*60)},
		{Channel: channels.WhatsApp, Hours: openEveryDay(0, 24*60)},
	}, rules.SendingWindows)
	assert.True(t, night.Open, "a window left out is open all day")
}
