package frequencycap_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Globex caps SMS at three a day, and Germany's numbers at one an hour (fixtures/frequency_caps.yml).
const (
	bostonNumber = "+16175550142"
	berlinNumber = "+49301234567"
)

// claimFor runs an empty claim of an SMS to number under the Frequency cap's locks.
func claimFor(t *testing.T, env *testhelper.TestEnv, number string) func() error {
	t.Helper()
	return claimIn(t, env, fixtures.GlobexID, number)
}

// claimIn is claimFor in the Workspace ws.
func claimIn(t *testing.T, env *testhelper.TestEnv, ws int64, number string) func() error {
	t.Helper()
	return func() error {
		return testhelper.Module[*frequencycap.Module](env).Within(t.Context(), env.DB.Scoped(ws),
			frequencycap.Claim{Channel: channels.SMS, Destinations: []string{number}},
			func(*ent.DestinationLocked, frequencycap.Standings) error { return nil })
	}
}

func lockOf(number string) int64 { return lockIn(fixtures.GlobexID, number) }

// lockIn is lockOf in the Workspace ws.
func lockIn(ws int64, number string) int64 {
	return postgres.DestinationKey(frequencycap.LockKind, ws, string(channels.SMS), number)
}

// A country's row outranks the Channel's for a number of that country, and a row with no maximum
// removes the cap there: a claim for a German number takes no lock, while one for a number of
// another country still waits for its own under the Channel's cap.
func TestARowOfACountryWithNoMaximumRemovesTheCapForItsNumbers(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())

	berlin := env.RunBesideKey(t, lockIn(fixtures.DomUncappedID, berlinNumber), claimIn(t, env, fixtures.DomUncappedID, berlinNumber))
	boston := env.QueueBehindKey(t, lockIn(fixtures.DomUncappedID, bostonNumber), testhelper.Writer{Name: "boston", Run: claimIn(t, env, fixtures.DomUncappedID, bostonNumber)})

	require.NoError(t, berlin)
	require.NoError(t, boston["boston"])
}

// A country's own cap holds its numbers: a claim for a German number waits for its lock.
func TestTheCapOfACountryHoldsItsNumbers(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())

	errs := env.QueueBehindKey(t, lockOf(berlinNumber), testhelper.Writer{Name: "berlin", Run: claimFor(t, env, berlinNumber)})

	require.NoError(t, errs["berlin"])
}
