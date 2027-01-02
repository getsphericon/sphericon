package fixtures_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The contract check and a linked checkout run a Mailpit on a port of their own, and the seeded sender
// has to deliver there: on any other port nothing answers, or the Mailpit of another checkout does.
func TestSeedPointsTheSMTPSenderAtTheMailpitPort(t *testing.T) {
	sqlDB := testhelper.RealDB(t)
	cipher := testhelper.Cipher(t)

	require.NoError(t, fixtures.Seed(t.Context(), sqlDB, cipher, filepath.Join(testhelper.ProjectRoot(), "fixtures"), 3025))

	client := testhelper.UnscopedOf(ent.NewClient(ent.Driver(db.NewDriver(sqlDB))))
	sender := client.Integration.GetX(t.Context(), fixtures.IntegrationAcmeDefaultID)
	require.NotNil(t, sender.ConnectionID)
	account := client.Connection.GetX(t.Context(), *sender.ConnectionID)
	authorization, err := cipher.Decrypt(account.AuthorizationEncrypted)
	require.NoError(t, err)
	require.JSONEq(t, `{"host":"127.0.0.1","port":"3025"}`, string(authorization))
}
