package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Whether a sender is a Built-in provider's is its Provider's manifest (ADR 0327): the Test inbox is
// Built-in and has nothing to flag, and a sender of any other Provider with no Connection is a fault
// that is held, says why and shows no Built-in treatment.
func TestSiteIntegrationsBuiltInIsTheManifestsNotTheMissingConnection(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.StrandedOwnerUnaEmail)
	rows, err := c.SiteIntegrationsList(t.Context(), siteapi.SiteIntegrationsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.StrandedID)})
	require.NoError(t, err)
	byID := func(id int64) siteapi.SiteIntegrationResource {
		row, ok := lo.Find(rows, func(r siteapi.SiteIntegrationResource) bool { return r.ID == testhelper.EID[siteapi.EntityID](id) })
		require.True(t, ok)
		return row
	}

	inbox := byID(fixtures.IntegrationStrandedInboxID)
	assert.True(t, inbox.BuiltIn)
	assert.True(t, inbox.ConnectionHold.Null, "a Built-in provider has no account to hold it")
	assert.False(t, inbox.NeedsAttention, "and no unlimited warning or setup to flag")

	smtp := byID(fixtures.IntegrationStrandedDefaultID)
	assert.False(t, smtp.BuiltIn, "having no Connection does not make a sender Built-in")
	assert.Equal(t, siteapi.HoldReasonNoConnection, smtp.ConnectionHold.Value)
	assert.True(t, smtp.NeedsAttention)
}
