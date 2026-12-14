package outboundmessages_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The fixtures already hold the one message of Broadcast recipient 1000 (key "broadcast:1000").
const welcomeStep = "9c2251c9-031a-5e1e-b3a5-d4d37085ffe8"

func recipientRequest(t *testing.T, env *testhelper.TestEnv, key string) outboundmessages.Request {
	t.Helper()
	req := marketing(t, env, key, fixtures.ContactAliceID)
	req.Ref = outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastSentID, RecipientID: fixtures.BroadcastRecipientSentID}
	return req
}

func stepRequest(t *testing.T, env *testhelper.TestEnv, key string) outboundmessages.Request {
	t.Helper()
	req := marketing(t, env, key, fixtures.ContactAliceID)
	req.Ref = outboundmessages.AutomationRef{
		AutomationID: fixtures.AutomationWelcomeSeriesID,
		RunID:        fixtures.AutomationRunWelcomeCompletedID,
		Step: automationstep.Sent{VersionStep: automationstep.VersionStep{
			VersionID: fixtures.AutomationWelcomeSeriesVersionID, StepID: automationstep.MustParseID(welcomeStep)}, Version: 1},
	}
	return req
}

// violated is the name of the unique key the error broke, "" when it broke none.
func violated(err error) string {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == pgerrcode.UniqueViolation {
		return pgErr.ConstraintName
	}
	return ""
}

func TestASecondMessageForOneRecipientUnderAnotherKeyIsAFault(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := newModule(env).Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), recipientRequest(t, env, "other-key"))
	assert.Equal(t, "outbound_messages_workspace_id_broadcast_recipient_id_key", violated(err))
}

func TestASecondMessageForOneStepUnderAnotherKeyIsAFault(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	scope := env.DB.Scoped(fixtures.AcmeID)
	_, err := m.Send(t.Context(), scope, stepRequest(t, env, "step-key-1"))
	require.NoError(t, err)
	_, err = m.Send(t.Context(), scope, stepRequest(t, env, "step-key-2"))
	assert.Equal(t, "outbound_messages_workspace_id_automation_run_id_step_key", violated(err))
}

func TestTheSameKeyForARecipientOrAStepReplays(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	scope := env.DB.Scoped(fixtures.AcmeID)

	res, err := m.Send(t.Context(), scope, recipientRequest(t, env, "broadcast:1000"))
	require.NoError(t, err)
	assert.True(t, res.Replayed)

	_, err = m.Send(t.Context(), scope, stepRequest(t, env, "step-key"))
	require.NoError(t, err)
	res, err = m.Send(t.Context(), scope, stepRequest(t, env, "step-key"))
	require.NoError(t, err)
	assert.True(t, res.Replayed)
}
