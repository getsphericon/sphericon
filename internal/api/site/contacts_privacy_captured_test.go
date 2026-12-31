package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/capturedmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An address with no Contact and no delivery record, held by a Captured message alone, is still
// reported as held.
func TestSiteContactsLookupAddressHeldOnlyByACapturedMessage(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: eid(fixtures.GlobexID)}
	form := &siteapi.SitePrivacyLookupInput{Address: fixtures.CapturedMessageGlobexWelcomeRecipient}

	holdings, err := jane.SitePrivacyLookupsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, heldOnEmail(siteapi.SiteContactHoldings{CapturedMessages: 1}), *holdings)
}

// Deleting a Test inbox stops capturing and keeps what it captured until it expires; only a
// Workspace deletion removes it sooner.
func TestDeletingATestInboxKeepsItsCapturedMessages(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteIntegrationsDeleteParams{WorkspaceID: eid(fixtures.GlobexID), IntegrationID: eid(fixtures.IntegrationGlobexInboxID)}

	err := jane.SiteIntegrationsDelete(t.Context(), params)

	require.NoError(t, err)
	kept := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
	assert.ElementsMatch(t, []int64{fixtures.CapturedMessageGlobexWelcomeID, fixtures.CapturedMessageGlobexNewsletterID}, kept)
}
