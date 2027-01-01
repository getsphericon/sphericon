package site_test

import (
	"bytes"
	"net/http"
	"net/url"
	"path"
	"strings"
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

// onAppRoute is the address of key on the Instance's own image route.
func onAppRoute(env *testhelper.TestEnv, key string) string { return mediaOn(env.AppURL, key) }

// mediaOn is the address of key on the image route of the base.
func mediaOn(base, key string) string { return paths.MediaEndpoint.Link(key).On(origin.Origin(base)) }

// mediaRoute is the image route of the base, which the keys follow.
func mediaRoute(base string) string { return applink.At(paths.Media).On(origin.Origin(base)) + "/" }

// mediaOrigin is the operator's media origin of the tests: a CDN or public bucket domain that
// serves the keys at its root.
const mediaOrigin = "https://media.example.test"

// ownLinkOrigin and ownIngestOrigin are the origins of an Instance that gives its mail's links and the addresses
// it hands to providers a host of their own.
const ownLinkOrigin, ownIngestOrigin = "https://links.example", "https://ingest.example"

func withOwnOrigins(c *config.Config) { c.LinkURL, c.IngestURL = ownLinkOrigin, ownIngestOrigin }

func originOf(t *testing.T, address string) string {
	t.Helper()
	u, err := url.Parse(address)
	require.NoError(t, err)
	return u.Scheme + "://" + u.Host
}

// An upload's address is on the media origin when the operator set one, even for a Workspace whose Tracking
// domain serves; else on the Workspace's serving Tracking domain; else on the link origin or, without one
// of its own, the Instance's. Umbrella serves t.umbrella.test, Acme's Tracking domain never served, and
// Quill retired its serving one for one that does not serve yet. Sam is the Umbrella admin whose Second
// factor satisfies its Two-factor requirement.
func TestAnUploadIsAddressedOnTheOriginThatServesTheWorkspacesPictures(t *testing.T) {
	plain := func(*config.Config) {}
	withMedia := func(c *config.Config) { c.MediaURL = mediaOrigin }
	serving := mediaRoute("https://" + fixtures.TrackingDomainServingHost)
	for name, tc := range map[string]struct {
		configure   func(*config.Config)
		email       string
		workspaceID int64
		want        string
	}{
		"a serving Tracking domain":               {plain, fixtures.SecondFactorSamEmail, fixtures.UmbrellaID, serving},
		"a Tracking domain replaced by a new one": {plain, fixtures.QuillOwnerQuinnEmail, fixtures.QuillID, applink.At(paths.Media).String() + "/"},
		"a media origin":                          {withMedia, fixtures.SecondFactorSamEmail, fixtures.UmbrellaID, mediaOrigin + "/"},
		"a link origin":                           {withOwnOrigins, fixtures.OwnerJohnEmail, fixtures.AcmeID, mediaRoute(ownLinkOrigin)},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithConfig(tc.configure))
			member := uploader(t, env, tc.email)
			params := siteapi.SiteImagesCreateParams{WorkspaceID: eid(tc.workspaceID)}
			form := siteapi.SiteImagesCreateReq{Data: bytes.NewReader(pngFile(t, 2, 2))}

			img, err := member.SiteImagesCreate(t.Context(), form, params)

			require.NoError(t, err)
			base, _ := path.Split(strings.TrimPrefix(img.URL, env.AppURL))
			assert.Equal(t, tc.want, base)
		})
	}
}

// A picture is served on its Workspace's Tracking hosts, one retired since it was addressed there
// included, on the link origin, and always on the Instance's own image route, which a CDN before the
// media origin may read.
func TestAPictureIsServedOnEveryOriginItMayBeAddressedOn(t *testing.T) {
	key := fixtures.ImageUmbrellaBannerKey
	plain := func(*config.Config) {}
	on := func(base string) func(*testhelper.TestEnv) string {
		return func(*testhelper.TestEnv) string { return mediaOn(base, key) }
	}
	for name, tc := range map[string]struct {
		configure func(*config.Config)
		address   func(*testhelper.TestEnv) string
	}{
		"its Tracking host":                     {plain, on("https://" + fixtures.TrackingDomainServingHost)},
		"a retired Tracking host":               {plain, on("https://" + fixtures.TrackingDomainRetiredHost)},
		"the link origin":                       {withOwnOrigins, on(ownLinkOrigin)},
		"the Instance's route beside the media": {func(c *config.Config) { c.MediaURL = mediaOrigin }, func(env *testhelper.TestEnv) string { return onAppRoute(env, key) }},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithConfig(tc.configure))

			served := fetch(t, env, tc.address(env))

			assert.Equal(t, http.StatusOK, served.status)
			picture := fixtureImage(t, key)
			assert.Equal(t, picture, served.body)
		})
	}
}

// A Workspace's Tracking host serves no other Workspace's pictures: Umbrella's not Acme's.
func TestATrackingHostHidesAnotherWorkspacesPictures(t *testing.T) {
	env := testhelper.Setup(t)

	answer := fetch(t, env, mediaOn("https://"+fixtures.TrackingDomainServingHost, fixtures.ImageAcmeLogoKey))

	assert.Equal(t, http.StatusNotFound, answer.status)
}

// With a link origin of its own, the links of the mail of a Workspace without a serving Tracking domain
// are on it: here the unsubscribe link.
func TestTheLinksOfTheMailAreOnTheLinkOrigin(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(withOwnOrigins))

	unsubscribe, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{WorkspaceID: fixtures.AcmeID, Destination: "pat@example.com"})

	require.NoError(t, err)
	host := originOf(t, unsubscribe)
	assert.Equal(t, ownLinkOrigin, host)
}

// With an ingest origin of its own, the addresses given to providers are on it: an Integration's hook and a
// source's.
func TestTheHooksOfIntegrationsAreOnTheIngestOrigin(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(withOwnOrigins))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteIntegrationsListParams{WorkspaceID: eid(fixtures.AcmeID)}

	integrations, err := john.SiteIntegrationsList(t.Context(), params)

	require.NoError(t, err)
	hooks := lo.Uniq(lo.Map(integrations, func(integration siteapi.SiteIntegrationResource, _ int) string {
		return originOf(t, integration.HookURL)
	}))
	assert.Equal(t, []string{ownIngestOrigin}, hooks)
}

func TestTheDeliveryAddressOfASourceIsOnTheIngestOrigin(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(withOwnOrigins))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.AcmeID)}

	catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	segment, found := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool { return entry.ProviderID == "segment" })
	require.True(t, found)
	assert.Equal(t, paths.EventSourceDelivery.Link("segment").On(ownIngestOrigin), segment.EventSourceUrls.Value.Delivery)
}

// A Broadcast whose body holds a picture's address on the media origin and one on the Instance's
// image route lists neither host as new, though no send made them known: they are the Workspace's
// own picture hosts. Another host stays new.
func TestTheMediaAndInstanceHostsAreNeverNew(t *testing.T) {
	// The fixture draft's body names the Instance's own image route at this origin and the media origin.
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.MediaURL = mediaOrigin; c.AppURL = "http://127.0.0.1:3300" }))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastReviewMediaID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	hosts := reviewedHosts(review)
	assert.ElementsMatch(t, []reviewedHost{
		{Host: "cdn.shopfront.io", New: true, Uses: imageUse},
		{Host: "127.0.0.1", New: false, Uses: imageUse},
		{Host: "media.example.test", New: false, Uses: imageUse},
	}, hosts)
}
