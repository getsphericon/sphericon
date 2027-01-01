package sendingwindow_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/sendpolicy"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Globex's texts may go at any hour, but Germany's numbers only from 9:00 to 17:00 on workdays
// (fixtures/sending_windows.yml): the rule read from the rows holds them, and sendpolicy judges by it.
const (
	bostonNumber = "+16175550142"
	berlinNumber = "+49301234567"
)

func globexSMS(t *testing.T, env *testhelper.TestEnv) sendpolicy.WindowRule {
	t.Helper()
	rule, err := sendingwindow.New().Rule(t.Context(), scoped.New(env.DB, fixtures.GlobexID), channels.SMS)
	require.NoError(t, err)
	return rule
}

func judge(t *testing.T, rule sendpolicy.WindowRule, number string, contactZone *string, at time.Time) sendpolicy.Judgement {
	t.Helper()
	j, err := rule.Judge(number, contactZone, at)
	require.NoError(t, err)
	return j
}

func TestACountrysWindowOutranksTheChannelsForItsNumbers(t *testing.T) {
	env := testhelper.Setup(t)
	rule := globexSMS(t, env)
	saturday := time.Date(2027, time.January, 16, 12, 0, 0, 0, time.UTC)

	german := judge(t, rule, berlinNumber, nil, saturday)
	american := judge(t, rule, bostonNumber, nil, saturday)

	assert.False(t, german.Open)
	assert.WithinDuration(t, time.Date(2027, time.January, 18, 8, 0, 0, 0, time.UTC), german.Opens, 0, "Monday at 9:00 in Berlin")
	assert.True(t, american.Open, "the Channel's window holds the other numbers")
}

// No law sets hours for email: no window holds it.
func TestAChannelWithNoWindowIsOpenAtEveryMoment(t *testing.T) {
	env := testhelper.Setup(t)
	rule, err := sendingwindow.New().Rule(t.Context(), scoped.New(env.DB, fixtures.GlobexID), channels.Email)
	require.NoError(t, err)

	j := judge(t, rule, "ada@example.com", nil, time.Date(2027, time.January, 16, 3, 0, 0, 0, time.UTC))

	assert.True(t, j.Open)
	assert.False(t, j.Windowed)
}
