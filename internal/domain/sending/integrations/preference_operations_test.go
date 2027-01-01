package integrations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestPreferenceBotLabelIsPublicAndWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	bots := testhelper.Module[*integrations.Module](env)
	label, err := bots.BotLabel(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.IntegrationAcmeTelegramID)
	require.NoError(t, err)
	assert.Equal(t, "@acme_fixture_bot", label)

	label, err = bots.BotLabel(t.Context(), scoped.New(env.DB, fixtures.GlobexID), fixtures.IntegrationAcmeTelegramID)
	require.NoError(t, err)
	assert.Empty(t, label)
}
