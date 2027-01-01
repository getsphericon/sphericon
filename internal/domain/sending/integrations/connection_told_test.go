package integrations_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The end of a stop is told to those who were told of the stop, and only to them (ADR 0327).

func TestAStopUndoneBeforeItsNoticeHasNoEndToTell(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	id := acmeSes(t, s)

	reads(t, env, s, id, shutdown)
	reads(t, env, s, id, healthy)

	assert.Empty(t, env.SystemMail.Messages())
}

func TestAStopFoundWhilePausedHasNoEndToTell(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.DoomedID)
	id := int64(fixtures.ConnectionDoomedPausedID)
	reads(t, env, s, id, shutdown)
	require.Empty(t, env.SystemMail.Messages())
	setPaused(t, s, id, false)

	reads(t, env, s, id, healthy)

	assert.Empty(t, env.SystemMail.Messages())
}

func TestUnusableSettingsOfAConnectionThatSendsNothingReadAgainAreToldOnce(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	id := accountOf(t, s, fixtures.IntegrationAcmeSesNoAdapterID)
	judged(t, env, s, id, unreadable)
	before := subjects(env.SystemMail.Messages())
	name := connectionName(t, s, fixtures.IntegrationAcmeSesNoAdapterID)
	require.Equal(t, []string{"Action required: " + name + " needs attention in Acme"}, before)

	judged(t, env, s, id, usable)
	judged(t, env, s, id, usable)

	msgs := env.SystemMail.Messages()
	want := []string{before[0], name + " no longer needs attention in Acme"}
	require.Equal(t, want, subjects(msgs))
	words, _, _ := strings.Cut(msgs[1].Text, env.AppURL)
	assert.NotContains(t, msgs[1].Subject+words, "send")
}

// A save of new credentials forgets what was told: a later stop and its end are told of their own.
func TestASaveOfNewCredentialsForgetsTheStopToldOf(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	id := acmeSes(t, s)
	reads(t, env, s, id, shutdown)
	before := subjects(env.SystemMail.Messages())
	require.NotEmpty(t, before)

	newCredentials(t, env, s, id)

	toldAt := stateOfAccount(t, s, id).StopToldAt
	assert.Nil(t, toldAt)
}

// The stop was never told, so its end is not; the probation that follows it is.
func TestAnUntoldStopThatTurnsIntoProbationTellsTheProbation(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	id := acmeSes(t, s)
	name := connectionName(t, s, fixtures.IntegrationAcmeSesLiveID)

	reads(t, env, s, id, shutdown)
	reads(t, env, s, id, probation)

	got := subjects(env.SystemMail.Messages())
	assert.Equal(t, []string{name + " is under review by its provider in Acme"}, got)
}

func TestTheIdleEndOfAStopOnProbationDoesNotSayThereIsNothingToDo(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	id := accountOf(t, s, fixtures.IntegrationAcmeSesNoAdapterID)
	judged(t, env, s, id, unreadable)
	require.NotEmpty(t, env.SystemMail.Messages())
	reads(t, env, s, id, probation)

	judged(t, env, s, id, usable)

	msgs := env.SystemMail.Messages()
	end := msgs[len(msgs)-1]
	assert.Contains(t, end.Text, "under review")
	assert.NotContains(t, end.Text, "nothing for you to do")
}

func setPaused(t *testing.T, s *scoped.Scoped, id int64, paused bool) {
	t.Helper()
	// test writes: the pause is the case under test
	require.NoError(t, s.Connection().UpdateOneID(id).SetPaused(paused).Exec(t.Context()))
}
