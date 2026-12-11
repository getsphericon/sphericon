package site_test

import (
	"net/http"
	"net/url"
	"path"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// uploadedTo is the Image an upload of file to the Workspace ws's image library answers with.
func uploadedTo(t *testing.T, client *siteapi.Client, ws siteapi.EntityId, file []byte) *siteapi.SiteImage {
	t.Helper()
	img, err := uploadImageTo(t, client, ws, file)
	require.NoError(t, err)
	return img
}

// keyOf is the object key an Image's address ends with.
func keyOf(t *testing.T, address string) string {
	t.Helper()
	u, err := url.Parse(address)
	require.NoError(t, err)
	return path.Base(u.Path)
}

// onAppRoute is the address of key on the Instance's own image route.
func onAppRoute(env *testhelper.TestEnv, key string) string { return env.AppURL + "/media/" + key }

// A Workspace whose Tracking domain serves gets its uploads' addresses on it, and the Tracking
// domain serves them; a Workspace without one gets them on the Instance's own origin. Sam is the
// Umbrella admin whose Second factor satisfies its Two-factor requirement; Umbrella serves
// t.umbrella.test, and Acme's Tracking domain never served.
func TestAnUploadIsAddressedOnTheWorkspacesTrackingDomain(t *testing.T) {
	env := testhelper.Setup(t)
	file := pngFile(t, 2, 2)

	umbrella := uploadedTo(t, uploader(t, env, fixtures.SecondFactorSamEmail), testhelper.EID[siteapi.EntityId](fixtures.UmbrellaID), file)
	acme := uploadedTo(t, uploader(t, env, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityId](fixtures.AcmeID), file)
	onTrackingDomain := fetch(t, env, umbrella.URL)

	assert.Regexp(t, `^https://`+regexp.QuoteMeta(fixtures.TrackingDomainServingHost)+`/media/[0-9a-f]{32}\.png$`, umbrella.URL)
	assert.Regexp(t, `^`+regexp.QuoteMeta(env.AppURL)+`/media/[0-9a-f]{32}\.png$`, acme.URL)
	assert.Equal(t, http.StatusOK, onTrackingDomain.status)
	assert.Equal(t, file, onTrackingDomain.body)
}

// mediaOrigin is the operator's media origin of the tests: a CDN or public bucket domain that
// serves the keys at its root.
const mediaOrigin = "https://media.example.test"

// With a media origin set, every upload's address is on it, even a Workspace's whose Tracking
// domain serves; the Instance's own image route keeps serving the key, so a CDN whose origin is the
// app still has one.
func TestAnUploadIsAddressedOnTheMediaOrigin(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.MediaURL = mediaOrigin }))
	file := pngFile(t, 2, 2)

	img := uploadedTo(t, uploader(t, env, fixtures.SecondFactorSamEmail), testhelper.EID[siteapi.EntityId](fixtures.UmbrellaID), file)
	key := keyOf(t, img.URL)
	onApp := fetch(t, env, onAppRoute(env, key))

	assert.Regexp(t, `^`+regexp.QuoteMeta(mediaOrigin)+`/[0-9a-f]{32}\.png$`, img.URL)
	assert.Equal(t, http.StatusOK, onApp.status)
	assert.Equal(t, file, onApp.body)
}

// An address is kept as it was built: once the Workspace stops serving its Tracking domain, a new
// upload's address is on the Instance's origin, and the earlier address still serves, on its own
// host (retired, it keeps serving what was sent on it) and on the Instance's image route.
// Removing Umbrella's serving t.umbrella.test retires it and makes the pending go.umbrella.test
// current, which does not serve yet.
func TestAnAddressIssuedBeforeTheBaseChangesKeepsServing(t *testing.T) {
	env := testhelper.Setup(t)
	sam := uploader(t, env, fixtures.SecondFactorSamEmail)
	file := pngFile(t, 2, 2)
	before := uploadedTo(t, sam, testhelper.EID[siteapi.EntityId](fixtures.UmbrellaID), file)

	err := sam.SiteTrackingDomainsRemove(t.Context(), siteapi.SiteTrackingDomainsRemoveParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.UmbrellaID), ID: testhelper.EID[siteapi.EntityId](fixtures.TrackingDomainServingID)})
	require.NoError(t, err)
	after := uploadedTo(t, sam, testhelper.EID[siteapi.EntityId](fixtures.UmbrellaID), pngFile(t, 2, 2))
	onItsHost := fetch(t, env, before.URL)
	onApp := fetch(t, env, onAppRoute(env, keyOf(t, before.URL)))

	assert.Regexp(t, `^https://`+regexp.QuoteMeta(fixtures.TrackingDomainServingHost)+`/media/`, before.URL)
	assert.Regexp(t, `^`+regexp.QuoteMeta(env.AppURL)+`/media/[0-9a-f]{32}\.png$`, after.URL)
	assert.Equal(t, file, onItsHost.body)
	assert.Equal(t, file, onApp.body)
}

// A Broadcast whose body holds a picture's address on the media origin and one on the Instance's
// image route lists neither host as new, though no send made them known: they are the Workspace's
// own picture hosts. Another host stays new.
func TestTheMediaAndInstanceHostsAreNeverNew(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.MediaURL = mediaOrigin }))
	id := int64(fixtures.BroadcastDraftID)
	key := fixtures.ImageGlobexLogoKey
	writeBody(t, env, id, `<p><img src="`+mediaOrigin+"/"+key+`"><img src="`+onAppRoute(env, key)+`">`+
		`<img src="https://cdn.shopfront.io/logo.png"></p>`)
	appHost, err := url.Parse(env.AppURL)
	require.NoError(t, err)

	got := reviewedHosts(reviewOf(t, env, id))

	assert.ElementsMatch(t, []reviewedHost{
		{Host: "cdn.shopfront.io", New: true, Uses: imageUse},
		{Host: appHost.Hostname(), New: false, Uses: imageUse},
		{Host: "media.example.test", New: false, Uses: imageUse},
	}, got)
}
