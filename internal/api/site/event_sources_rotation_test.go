package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A rotation answers a new Key once and leaves its predecessor a day more. The predecessor of the rotation
// before it, expired since, goes.
func TestSiteEventSourcesCreateKeyRotation(t *testing.T) {
	for name, tc := range map[string]struct {
		inputID, keyID int64
		prefix         string
	}{
		"the first":            {fixtures.EventInputsWebsiteID, fixtures.EventInputsKeyWebsiteID, "inwebsitekey"},
		"after a finished one": {fixtures.EventInputsRotatedID, fixtures.EventInputsKeyRotatedID, "inrotatedkp2"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			ada := env.SiteActor(t, fixtures.EventInputsAdminEmail)
			params := siteapi.SiteEventSourcesCreateKeyRotationParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(tc.inputID)}

			rotated, err := ada.SiteEventSourcesCreateKeyRotation(t.Context(), params)

			require.NoError(t, err)
			key := credentials.EventSourceKey.Parse(rotated.Key)
			require.NotNil(t, key, "the Key is a well-formed value")
			assert.Equal(t, siteapi.NewNilString(key.Prefix), rotated.Resource.KeyPrefix)
			assert.True(t, rotated.Resource.KeyExpiresAt.Null)
			previous := rotated.Resource.PreviousKey.Value
			assert.Equal(t, tc.prefix, previous.Prefix)
			assert.WithinDuration(t, env.FixturesNow().Add(-10*24*time.Hour), time.Time(previous.IssuedAt), time.Second)
			assert.WithinDuration(t, env.FixturesNow().Add(24*time.Hour), time.Time(previous.ExpiresAt), time.Second)
			keys := storedInputKeys(t, env, tc.inputID)
			assert.Equal(t, []string{tc.prefix, key.Prefix}, keys)
			stored := env.Unscoped.EventSourceKey.GetX(t.Context(), tc.keyID)
			assert.WithinDuration(t, env.FixturesNow().Add(24*time.Hour), *stored.ExpiresAt, time.Second)
		})
	}
}

// The Keys that open an input are the current one and, during a rotation's overlap, its predecessor with the
// end of the overlap.
func TestSiteEventSourcesListKeys(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.EventInputsOwnerEmail)
	for name, tc := range map[string]struct {
		inputID int64
		want    []siteapi.EntityID
		expires []bool
	}{
		"during a rotation": {fixtures.EventInputsRotatingID,
			[]siteapi.EntityID{eid(fixtures.EventInputsKeyRotatingID), eid(fixtures.EventInputsKeyRotatingPreviousID)}, []bool{false, true}},
		"after a rotation": {fixtures.EventInputsRotatedID, []siteapi.EntityID{eid(fixtures.EventInputsKeyRotatedID)}, []bool{false}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteEventSourcesListKeysParams{WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(tc.inputID)}

			keys, err := ivy.SiteEventSourcesListKeys(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(keys, func(key siteapi.SiteEventSourceKeyResource, _ int) siteapi.EntityID { return key.ID })
			expires := lo.Map(keys, func(key siteapi.SiteEventSourceKeyResource, _ int) bool { return !key.ExpiresAt.Null })
			assert.Equal(t, tc.want, ids)
			assert.Equal(t, tc.expires, expires)
		})
	}
}

func TestSiteEventSourcesRetireKeyEndsTheOverlap(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.EventInputsOwnerEmail)
	params := siteapi.SiteEventSourcesRetireKeyParams{
		WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsRotatingID), KeyID: eid(fixtures.EventInputsKeyRotatingPreviousID),
	}

	err := ivy.SiteEventSourcesRetireKey(t.Context(), params)

	require.NoError(t, err)
	keys := storedInputKeys(t, env, fixtures.EventInputsRotatingID)
	assert.Equal(t, []string{"inrotatingp2"}, keys)
}

// A Key is retired through the input that holds it.
func TestSiteEventSourcesRetireKeyDoesNotFindTheKeyOfAnotherInput(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.EventInputsOwnerEmail)
	params := siteapi.SiteEventSourcesRetireKeyParams{
		WorkspaceID: eid(fixtures.EventInputsID), InputID: eid(fixtures.EventInputsRotatingID), KeyID: eid(fixtures.EventInputsKeyWebsiteID),
	}

	err := ivy.SiteEventSourcesRetireKey(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	keys := storedInputKeys(t, env, fixtures.EventInputsWebsiteID)
	assert.Equal(t, []string{"inwebsitekey"}, keys)
}
