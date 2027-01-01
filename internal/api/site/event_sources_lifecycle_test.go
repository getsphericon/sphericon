package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/inputtrust"
)

// A disabled input takes no delivery and keeps its Keys.
func TestSiteEventSourcesDisable(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.EventInputsAdminEmail)
	params := siteapi.SiteEventSourcesDisableParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsWebsiteID)}

	err := ada.SiteEventSourcesDisable(t.Context(), params)

	require.NoError(t, err)
	standing := eventInputStandingOf(t, env, fixtures.EventInputsWebsiteID)
	assert.Equal(t, eventInputStanding{fixtures.EventInputsWebsiteName, false, inputtrust.Claim, false, []string{"inwebsitekey"}}, standing)
}

// An enabled input opens to the Keys it had. The time it was disabled does not extend the overlap of a
// rotation.
func TestSiteEventSourcesEnable(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	ada := env.SiteActor(t, fixtures.EventInputsAdminEmail)
	params := siteapi.SiteEventSourcesEnableParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsPausedID)}

	err := ada.SiteEventSourcesEnable(t.Context(), params)

	require.NoError(t, err)
	standing := eventInputStandingOf(t, env, fixtures.EventInputsPausedID)
	assert.Equal(t, eventInputStanding{fixtures.EventInputsPausedName, true, inputtrust.Claim, false, []string{"inpausedkey1", "inpausedkey2"}}, standing)
	previous := env.Unscoped.EventSourceKey.GetX(t.Context(), fixtures.EventInputsKeyPausedPreviousID)
	assert.WithinDuration(t, env.FixturesNow().Add(12*time.Hour), *previous.ExpiresAt, time.Second)
}

// Archiving revokes every Key, a rotation's predecessor among them, and keeps the history of the input.
func TestSiteEventSourcesArchive(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.EventInputsAdminEmail)
	params := siteapi.SiteEventSourcesArchiveParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsBackendID)}

	err := ada.SiteEventSourcesArchive(t.Context(), params)

	require.NoError(t, err)
	standing := eventInputStandingOf(t, env, fixtures.EventInputsBackendID)
	assert.Equal(t, eventInputStanding{fixtures.EventInputsBackendName, true, inputtrust.ServerOnly, true, []string{}}, standing)
	input := env.Unscoped.EventSourceInput.GetX(t.Context(), fixtures.EventInputsBackendID)
	assert.WithinDuration(t, env.FixturesNow().Add(-72*time.Hour), *input.LastDeliveredAt, time.Second)
}

// A restored input holds no Key until a new one is issued, and is as enabled as it was when it was archived.
func TestSiteEventSourcesUnarchive(t *testing.T) {
	for name, tc := range map[string]struct {
		inputID int64
		want    eventInputStanding
	}{
		"archived enabled": {fixtures.EventInputsArchivedID,
			eventInputStanding{fixtures.EventInputsArchivedName, true, inputtrust.Claim, false, []string{}}},
		"archived disabled": {fixtures.EventInputsArchivedPausedID,
			eventInputStanding{fixtures.EventInputsArchivedPausedName, false, inputtrust.Claim, false, []string{}}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ada := env.SiteActor(t, fixtures.EventInputsAdminEmail)
			params := siteapi.SiteEventSourcesUnarchiveParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(tc.inputID)}

			err := ada.SiteEventSourcesUnarchive(t.Context(), params)

			require.NoError(t, err)
			standing := eventInputStandingOf(t, env, tc.inputID)
			assert.Equal(t, tc.want, standing)
		})
	}
}
