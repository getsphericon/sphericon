package site_test

import (
	"net/http"
	"net/url"
	"path"
	"regexp"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// uploadedTo is the Image an upload of file to the Workspace ws's image library answers with.
func uploadedTo(t *testing.T, client *siteapi.Client, ws siteapi.EntityID, file []byte) *siteapi.SiteImage {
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

// mediaPrefix is the pattern of the start of an image's address on the image route of base.
func mediaPrefix(base string) string {
	return "^" + regexp.QuoteMeta(applink.At(paths.Media).On(origin.Origin(base))) + "/"
}

// onAppRoute is the address of key on the Instance's own image route.
func onAppRoute(env *testhelper.TestEnv, key string) string {
	return paths.MediaEndpoint.Link(key).On(origin.Origin(env.AppURL))
}

// A Workspace whose Tracking domain serves gets its uploads' addresses on it, and the Tracking
// domain serves them; a Workspace without one gets them on the Instance's own origin. Sam is the
// Umbrella admin whose Second factor satisfies its Two-factor requirement; Umbrella serves
// t.umbrella.test, and Acme's Tracking domain never served.
func TestAnUploadIsAddressedOnTheWorkspacesTrackingDomain(t *testing.T) {
	env := testhelper.Setup(t)
	file := pngFile(t, 2, 2)

	umbrella := uploadedTo(t, uploader(t, env, fixtures.SecondFactorSamEmail), testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID), file)
	acme := uploadedTo(t, uploader(t, env, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID), file)
	onTrackingDomain := fetch(t, env, umbrella.URL)

	assert.Regexp(t, mediaPrefix("https://"+fixtures.TrackingDomainServingHost)+`[0-9a-f]{32}\.png$`, umbrella.URL)
	assert.Regexp(t, mediaPrefix(env.AppURL)+`[0-9a-f]{32}\.png$`, acme.URL)
	assert.Equal(t, http.StatusOK, onTrackingDomain.status)
	assert.Equal(t, file, onTrackingDomain.body)
}

// A Workspace's Tracking host serves its own pictures and no other Workspace's, which the
// Instance's own image route serves.
func TestATrackingHostServesItsOwnWorkspacesPicturesOnly(t *testing.T) {
	env := testhelper.Setup(t)
	file := pngFile(t, 2, 2)
	acme := uploadedTo(t, uploader(t, env, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID), file)
	key := keyOf(t, acme.URL)

	onUmbrellaHost := fetch(t, env, paths.MediaEndpoint.Link(key).On(origin.Origin("https://"+fixtures.TrackingDomainServingHost)))
	onApp := fetch(t, env, onAppRoute(env, key))

	assert.Equal(t, http.StatusNotFound, onUmbrellaHost.status)
	assert.Equal(t, file, onApp.body)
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

	img := uploadedTo(t, uploader(t, env, fixtures.SecondFactorSamEmail), testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID), file)
	key := keyOf(t, img.URL)
	onApp := fetch(t, env, onAppRoute(env, key))

	assert.Regexp(t, `^`+regexp.QuoteMeta(mediaOrigin)+`/[0-9a-f]{32}\.png$`, img.URL)
	assert.Equal(t, http.StatusOK, onApp.status)
	assert.Equal(t, file, onApp.body)
}

// With a link origin of its own, the pictures of a Workspace without a serving Tracking domain and the
// links of its mail are on it, the addresses given to providers are on the ingest origin, and the link
// host serves the picture.
func TestWhatLeavesTheInstanceIsOnTheOriginMadeForIt(t *testing.T) {
	const links, ingest = "https://links.example", "https://ingest.example"
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.LinkURL, c.IngestURL = links, ingest }))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	file := pngFile(t, 2, 2)

	img := uploadedTo(t, uploader(t, env, fixtures.OwnerJohnEmail), acme, file)
	served := fetch(t, env, img.URL)
	unsubscribe, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{WorkspaceID: fixtures.AcmeID, Destination: "pat@example.com"})
	require.NoError(t, err)
	senders, err := john.SiteIntegrationsList(t.Context(), siteapi.SiteIntegrationsListParams{WorkspaceID: acme})
	require.NoError(t, err)
	hooks := lo.Uniq(lo.Map(senders, func(sender siteapi.SiteIntegrationResource, _ int) string { return originOf(t, sender.HookURL) }))
	catalog, err := john.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme})
	require.NoError(t, err)
	segment, found := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool { return entry.ProviderID == "segment" })
	require.True(t, found)

	picture, link := originOf(t, img.URL), originOf(t, unsubscribe)
	assert.Equal(t, links, picture)
	assert.Equal(t, file, served.body)
	assert.Equal(t, links, link)
	assert.Equal(t, []string{ingest}, hooks)
	assert.Equal(t, paths.EventSourceDelivery.Link("segment").On(ingest), segment.EventSourceUrls.Value.Delivery)
}

func originOf(t *testing.T, address string) string {
	t.Helper()
	u, err := url.Parse(address)
	require.NoError(t, err)
	return u.Scheme + "://" + u.Host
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
	before := uploadedTo(t, sam, testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID), file)

	err := sam.SiteTrackingDomainsRemove(t.Context(), siteapi.SiteTrackingDomainsRemoveParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID), TrackingDomainID: testhelper.EID[siteapi.EntityID](fixtures.TrackingDomainServingID)})
	require.NoError(t, err)
	after := uploadedTo(t, sam, testhelper.EID[siteapi.EntityID](fixtures.UmbrellaID), pngFile(t, 2, 2))
	onItsHost := fetch(t, env, before.URL)
	onApp := fetch(t, env, onAppRoute(env, keyOf(t, before.URL)))

	assert.Regexp(t, mediaPrefix("https://"+fixtures.TrackingDomainServingHost), before.URL)
	assert.Regexp(t, mediaPrefix(env.AppURL)+`[0-9a-f]{32}\.png$`, after.URL)
	assert.Equal(t, file, onItsHost.body)
	assert.Equal(t, file, onApp.body)
}

// A Broadcast whose body holds a picture's address on the media origin and one on the Instance's
// image route lists neither host as new, though no send made them known: they are the Workspace's
// own picture hosts. Another host stays new.
func TestTheMediaAndInstanceHostsAreNeverNew(t *testing.T) {
	// The fixture draft's body names the Instance's own image route at this origin and the media origin below.
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.MediaURL = mediaOrigin; c.AppURL = "http://127.0.0.1:3300" }))
	id := int64(fixtures.BroadcastReviewMediaID)

	got := reviewedHosts(reviewOf(t, env, id))

	assert.ElementsMatch(t, []reviewedHost{
		{Host: "cdn.shopfront.io", New: true, Uses: imageUse},
		{Host: "127.0.0.1", New: false, Uses: imageUse},
		{Host: "media.example.test", New: false, Uses: imageUse},
	}, got)
}
