package tracking_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Link identity token (ADR 0160) rides the click of a tracked link to the Workspace's own sites:
// the redirect adds it exactly when the click is recorded, the Workspace has turned it on, the
// destination is https on a listed host and the message went out less than 7 days ago.

// linkIdentityParam is the query parameter the token travels in: the name the tracker reads
// (packages/analytics), written out so a rename on either side fails here.
const linkIdentityParam = "sph_lit"

// readerClickTo is the click path of a link to dest in the tracked message of the SqLinkId Workspace
// (Link identity on for dest.test), which went to its reader an hour ago.
func readerClickTo(t *testing.T, env *testhelper.TestEnv, dest string) string {
	t.Helper()
	return clickPathTo(t, env, fixtures.OutboundMessageSqLinkIdTrackedID, dest)
}

// splitToken parses a redirect's Location into the destination without the token and the token.
func splitToken(t *testing.T, location string) (dest, token string) {
	t.Helper()
	u, err := url.Parse(location)
	require.NoError(t, err)
	token = u.Query().Get(linkIdentityParam)
	u.RawQuery = strings.TrimPrefix(strings.TrimSuffix(strings.Replace(u.RawQuery, linkIdentityParam+"="+token, "", 1), "&"), "&")
	return u.String(), token
}

// The click of a tracked link to a listed site carries the recipient's token, which names their
// Contact in the Workspace.
func TestAClickToAListedSiteCarriesTheRecipientsLinkIdentityToken(t *testing.T) {
	env := testhelper.Setup(t)

	click := readerClickTo(t, env, readerLink)
	followed := trackingGet(t, env, click)

	require.Equal(t, http.StatusFound, followed.Code)
	dest, token := splitToken(t, followed.Header().Get("Location"))
	assert.Equal(t, readerLink, dest)
	got, err := env.Tracker.DecodeLinkIdentity(token)
	require.NoError(t, err)
	assert.Equal(t, messagetoken.LinkIdentity{WorkspaceID: fixtures.SqLinkIdID, ContactID: fixtures.ContactSqLinkIdReaderID}, got)
}

// The token joins the destination's own query and leaves its fragment where it is.
func TestTheTokenKeepsTheDestinationsQueryAndFragment(t *testing.T) {
	env := testhelper.Setup(t)

	click := readerClickTo(t, env, "https://dest.test/a?utm_source=mail&q=a%20b#top")
	followed := trackingGet(t, env, click)

	location := followed.Header().Get("Location")
	// The exact bytes of the destination's own query are the fact under test.
	// ast-grep-ignore: no-url-joined-in-go-tests
	assert.True(t, strings.HasPrefix(location, "https://dest.test/a?utm_source=mail&q=a%20b&"+linkIdentityParam+"="), location)
	assert.True(t, strings.HasSuffix(location, "#top"), location)
}

// A machine's click gets it too: the tracker keeps a scanner out on the site.
func TestAMachinesClickCarriesTheToken(t *testing.T) {
	env := testhelper.Setup(t)

	click := readerClickTo(t, env, readerLink)
	followed := hit(t, env, click, scannerUA, personAddr)

	_, token := splitToken(t, followed.Header().Get("Location"))
	assert.NotEmpty(t, token)
}

// A Short tracked link of an SMS or a Telegram message carries it as an email's link does.
func TestAShortTrackedLinkCarriesTheToken(t *testing.T) {
	env := testhelper.Setup(t)

	short := env.Unscoped.TrackedLink.GetX(t.Context(), fixtures.TrackedLinkSqLinkIdID)
	followed := trackingGet(t, env, paths.ShortLinkEndpoint.Link(short.Token).String())

	require.Equal(t, http.StatusFound, followed.Code)
	dest, token := splitToken(t, followed.Header().Get("Location"))
	assert.Equal(t, fixtures.TrackedLinkSqLinkIdURL, dest)
	got, err := env.Tracker.DecodeLinkIdentity(token)
	require.NoError(t, err)
	assert.Equal(t, messagetoken.LinkIdentity{WorkspaceID: fixtures.SqLinkIdID, ContactID: fixtures.ContactSqLinkIdReaderID}, got)
}

// Switched off, no link carries it.
func TestWithLinkIdentityOffNoClickCarriesTheToken(t *testing.T) {
	env := testhelper.Setup(t)

	click := clickPathTo(t, env, fixtures.OutboundMessageGlobexAutomationCapturedID, readerLink)
	followed := trackingGet(t, env, click)

	assert.Equal(t, readerLink, followed.Header().Get("Location"))
}

// A link to a site off the list, or to a listed site over plain http, redirects without it.
func TestOnlyAnHTTPSLinkToAListedSiteCarriesTheToken(t *testing.T) {
	for _, dest := range []string{"https://other.test/a", "https://shop.dest.test/a", "http://dest.test/a"} {
		t.Run(dest, func(t *testing.T) {
			env := testhelper.Setup(t)
			click := readerClickTo(t, env, dest)

			followed := trackingGet(t, env, click)

			assert.Equal(t, dest, followed.Header().Get("Location"))
		})
	}
}

// A message sent 8 days ago carries no token; one sent 6 days ago still does.
func TestALinkOfAMessageSentSixDaysAgoCarriesTheToken(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	click := readerClickTo(t, env, readerLink)
	clock.Advance(6 * 24 * time.Hour)

	followed := trackingGet(t, env, click)

	_, token := splitToken(t, followed.Header().Get("Location"))
	assert.NotEmpty(t, token)
}

func TestALinkOfAMessageSentMoreThanSevenDaysAgoCarriesNoToken(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	click := readerClickTo(t, env, readerLink)
	clock.Advance(8 * 24 * time.Hour)

	followed := trackingGet(t, env, click)

	assert.Equal(t, readerLink, followed.Header().Get("Location"))
}

// A message that went out untracked records no click, and its link carries no token.
func TestAnUntrackedMessagesLinkCarriesNoToken(t *testing.T) {
	env := testhelper.Setup(t)
	click := clickPathTo(t, env, fixtures.OutboundMessageSqLinkIdUntrackedID, readerLink)

	followed := trackingGet(t, env, click)

	assert.Equal(t, readerLink, followed.Header().Get("Location"))
}

// A message whose tracking was withdrawn carries none, even once the default tracks again.
func TestAMessageWhoseTrackingWasWithdrawnCarriesNoToken(t *testing.T) {
	env := testhelper.Setup(t)

	click := clickPathTo(t, env, fixtures.OutboundMessageSqLinkIdWithdrawnID, readerLink)
	followed := trackingGet(t, env, click)

	assert.Equal(t, readerLink, followed.Header().Get("Location"))
}

// A Destination that refused tracking after the send gets none: the message went out tracked, and
// the refusal is a row.
func TestARefusalAfterTheSendTakesTheTokenOffTheLink(t *testing.T) {
	env := testhelper.Setup(t)
	click := clickPathTo(t, env, fixtures.OutboundMessageSqLinkIdRefusedID, readerLink)

	followed := trackingGet(t, env, click)

	assert.Equal(t, readerLink, followed.Header().Get("Location"))
}
