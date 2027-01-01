package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingdecision"
)

// A Workspace tracks by default until it changes the default (ADR 0120).
func TestAWorkspaceTracksByDefault(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.AcmeID)}

	workspace, err := mary.SiteWorkspacesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.EngagementTrackingDecisionTrack, workspace.EngagementTrackingDefault)
}

func TestAnOwnerSetsTheEngagementTrackingDefault(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesSetEngagementTrackingDefaultParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteSetEngagementTrackingDefaultInput{EngagementTrackingDefault: siteapi.EngagementTrackingDecisionDontTrack}

	set, err := john.SiteWorkspacesSetEngagementTrackingDefault(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.EngagementTrackingDecisionDontTrack, set.EngagementTrackingDefault)
	stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.Equal(t, trackingdecision.DontTrack, stored.EngagementTrackingDefault)
}

// The external API reads the default the Workspace has set: TrackOff does not track.
func TestTheExternalAPIReadsTheEngagementTrackingDefault(t *testing.T) {
	env := testhelper.Setup(t)
	server := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.TrackOffID, apitokens.ScopeContactsRead))

	workspace, err := server.WorkspaceGet(t.Context())

	require.NoError(t, err)
	assert.Equal(t, externalapi.EngagementTrackingDecisionDontTrack, workspace.Response.EngagementTrackingDefault)
}

func TestAMemberCannotSetTheEngagementTrackingDefault(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteWorkspacesSetEngagementTrackingDefaultParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteSetEngagementTrackingDefaultInput{EngagementTrackingDefault: siteapi.EngagementTrackingDecisionDontTrack}

	_, err := mary.SiteWorkspacesSetEngagementTrackingDefault(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.Equal(t, trackingdecision.Track, stored.EngagementTrackingDefault)
}
