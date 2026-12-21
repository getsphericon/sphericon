package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func setEngagementTrackingDefault(t *testing.T, c *siteapi.Client, d siteapi.EngagementTrackingDecision) (*siteapi.SiteEngagementTrackingDefaultResource, error) {
	t.Helper()
	// test writes: the Engagement tracking default switch is the operation under test: every caller asserts what it sets, its refusal or the Contacts the preview then leaves out
	return c.SiteWorkspacesSetEngagementTrackingDefault(t.Context(),
		&siteapi.SiteSetEngagementTrackingDefaultInput{EngagementTrackingDefault: d},
		siteapi.SiteWorkspacesSetEngagementTrackingDefaultParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
}

// A Workspace tracks by default until it changes the default (ADR 0120).
func TestAWorkspaceTracksByDefault(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	require.NoError(t, err)
	assert.Equal(t, siteapi.EngagementTrackingDecisionTrack, got.EngagementTrackingDefault)
}

// An Owner changes the Engagement tracking default, and the Workspace reads it on /site and /api.
func TestAnOwnerSetsTheEngagementTrackingDefault(t *testing.T) {
	env := testhelper.Setup(t)

	set, err := setEngagementTrackingDefault(t, env.SiteActor(t, fixtures.OwnerJohnEmail), siteapi.EngagementTrackingDecisionDontTrack)

	require.NoError(t, err)
	assert.Equal(t, siteapi.EngagementTrackingDecisionDontTrack, set.EngagementTrackingDefault)
	read, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).WorkspaceGet(t.Context())
	require.NoError(t, err)
	assert.EqualValues(t, "dont_track", read.Response.EngagementTrackingDefault)
}

// A Member may not change the default.
func TestAMemberCannotSetTheEngagementTrackingDefault(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := setEngagementTrackingDefault(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.EngagementTrackingDecisionDontTrack)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}
