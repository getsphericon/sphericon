package sendingrules_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingrules"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// newWorkspace creates a Workspace as the sign-up does.
func newWorkspace(t *testing.T, env *testhelper.TestEnv) *ent.Workspace {
	t.Helper()
	var ws *ent.Workspace
	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client, _ events.Publisher) error {
		var err error
		// test writes: the Workspace's creation is what the test starts from
		ws, err = testhelper.Module[*workspaces.Module](env).CreateIn(t.Context(), tx, "Fresh", nil)
		return err
	})
	require.NoError(t, err)
	return ws
}

// A new Workspace writes no cap or window row, yet sends and reads under the ADR 0137 and ADR 0134
// defaults.
func TestANewWorkspaceHasTheDefaultRulesWithNoRowsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	ws := newWorkspace(t, env)
	s := env.DB.Scoped(ws.ID)

	caps, err := s.FrequencyCap().Query().All(t.Context())
	require.NoError(t, err)
	windows, err := s.SendingWindow().Query().All(t.Context())
	require.NoError(t, err)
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

	assert.Empty(t, caps)
	assert.Empty(t, windows)
	assert.Equal(t, []frequencycap.Setting{{Channel: channels.SMS, MaxMessages: new(3), PeriodMinutes: new(24 * 60)}}, rules.FrequencyCaps)
	assert.Equal(t, channels.SMS, rules.SendingWindows[0].Channel)
	assert.Equal(t, sendingwindow.Default(channels.SMS).Hours, rules.SendingWindows[0].Hours)
	assert.True(t, noon.Open, "the default window is open at 10:00 local")
	assert.False(t, night.Open, "and closed at 1:00 local")
}
