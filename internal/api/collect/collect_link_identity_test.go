package collect_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/visitor"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Link identity token (ADR 0160) binds the Visitor the tracker presents it with to the recipient's
// Contact as a claim binds (ADR 0171): only an anonymous Visitor or one already that Contact's, its
// anonymous Events stitched, none of its Bindings handed over. The collect call answers 204
// whatever it binds.

// setLinkIdentity turns Acme's Link identity tokens on or off, as its Owner does.
func setLinkIdentity(t *testing.T, env *testhelper.TestEnv, enabled bool) {
	t.Helper()
	// test writes: the switch decides whether the token presented after it binds, which the callers assert
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesSetLinkIdentity(t.Context(),
		&siteapi.SiteSetLinkIdentityInput{LinkIdentityEnabled: enabled, LinkIdentityHosts: []siteapi.LinkIdentityHost{"acme.example"}},
		siteapi.SiteWorkspacesSetLinkIdentityParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
}

// linkToken is the Link identity token a tracked link's click gives contactID of Acme, for a message
// sent now, the Workspace's switch turned on as it is when such a token is signed.
func linkToken(t *testing.T, env *testhelper.TestEnv, contactID int64) string {
	t.Helper()
	setLinkIdentity(t, env, true)
	token, err := env.Tracker.LinkIdentityToken(messagetoken.LinkIdentity{WorkspaceID: fixtures.AcmeID, ContactID: contactID}, time.Now())
	require.NoError(t, err)
	return token
}

func presentToken(t *testing.T, c *collectapi.Client, visitorID, token string) {
	t.Helper()
	// test writes: presenting a Link identity token to the collect call is the operation under test of every caller: they assert the Visitor it binds or the nothing it binds
	require.NoError(t, c.CollectLinkIdentitiesCreate(t.Context(), &collectapi.CollectLinkIdentityInput{VisitorID: visitorID, Token: token}))
}

// visitorContact is the Contact Acme's Visitor is bound to, 0 while it is anonymous or not seen.
func visitorContact(t *testing.T, env *testhelper.TestEnv, visitorID string) int64 {
	t.Helper()
	vis, err := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID(visitorID)).Only(t.Context())
	if ent.IsNotFound(err) {
		return 0
	}
	require.NoError(t, err)
	return lo.FromPtr(vis.ContactID)
}

// An anonymous Visitor arriving with a valid token is bound to the Contact, and its earlier
// anonymous page views become the Contact's.
func TestALinkIdentityTokenBindsAnAnonymousVisitorAndStitchesItsPageViews(t *testing.T) {
	env := testhelper.Setup(t)
	const device = fixtures.EventAnonymousFirstVisitorID

	presentToken(t, env.CollectAcme(t), device, linkToken(t, env, fixtures.ContactBobID))

	bound := visitorContact(t, env, device)
	stitched := env.Unscoped.Event.Query().Where(event.VisitorID(device)).OnlyX(t.Context())
	other := env.Unscoped.Event.Query().Where(event.VisitorID(fixtures.EventAnonymousSecondVisitorID)).OnlyX(t.Context())
	assert.EqualValues(t, fixtures.ContactBobID, bound)
	assert.EqualValues(t, fixtures.ContactBobID, lo.FromPtr(stitched.ContactID))
	assert.Nil(t, other.ContactID, "another device stays anonymous")
}

// A token signed while the switch was on binds nobody once the Workspace turns it off.
func TestALinkIdentityTokenBindsNothingOnceTheWorkspaceTurnsThemOff(t *testing.T) {
	env := testhelper.Setup(t)
	const device = fixtures.EventAnonymousFirstVisitorID
	token := linkToken(t, env, fixtures.ContactBobID)
	setLinkIdentity(t, env, false)

	presentToken(t, env.CollectAcme(t), device, token)

	bound := visitorContact(t, env, device)
	assert.Zero(t, bound)
}

// A Visitor of another Contact stays where it is.
func TestALinkIdentityTokenLeavesAVisitorOfAnotherContact(t *testing.T) {
	env := testhelper.Setup(t)

	presentToken(t, env.CollectAcme(t), fixtures.VisitorLiamVisitorID, linkToken(t, env, fixtures.ContactBobID))

	bound := visitorContact(t, env, fixtures.VisitorLiamVisitorID)
	assert.EqualValues(t, fixtures.ContactLiamID, bound)
}

// A Telegram chat started from the Visitor before the token binds it stays out of the Contact's
// Bindings: no telegram.bound is recorded and the Contact's card lists no chat.
func TestALinkIdentityTokenHandsTheContactNoneOfTheVisitorsChats(t *testing.T) {
	env := testhelper.Setup(t)

	presentToken(t, env.CollectAcme(t), "dev-chat", linkToken(t, env, fixtures.ContactBobID))

	bound := visitorContact(t, env, "dev-chat")
	chat := env.Unscoped.Binding.Query().Where(binding.Destination(fixtures.BindingAcmeChatLinkIdentityDestination)).OnlyX(t.Context())
	bobsChats := contactChats(t, env, fixtures.ContactBobEmail)
	boundEvents := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	assert.EqualValues(t, fixtures.ContactBobID, bound)
	assert.Nil(t, chat.ContactID, "the chat stays the Visitor's")
	assert.Empty(t, bobsChats)
	assert.Empty(t, boundEvents)
}

// A wrong binding (a forwarded message) is corrected only by a proven Identify: a claim for another
// Contact leaves the Visitor where the token bound it, a proven one moves it.
func TestOnlyAProvenIdentifyMovesAVisitorATokenBound(t *testing.T) {
	env := testhelper.Setup(t)
	secret := fixtures.IdentitySecretAcmeSecret
	presentToken(t, env.CollectAcme(t), "dev-forwarded", linkToken(t, env, fixtures.ContactBobID))

	// test writes: the claimed Identify is the step the test checks: a claim leaves the Visitor where the token bound it
	env.IdentifyVisitor(t, "dev-forwarded", fixtures.ContactAliceEmail)
	claimed := visitorContact(t, env, "dev-forwarded")
	token := signed(t, secret, jwt.MapClaims{"email": fixtures.ContactAliceEmail, "exp": time.Now().Add(time.Hour).Unix()})
	err := identifyProven(t, env, collectapi.CollectIdentifyInput{
		VisitorID:     "dev-forwarded",
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(token)),
	})
	require.NoError(t, err)
	proven := visitorContact(t, env, "dev-forwarded")

	assert.EqualValues(t, fixtures.ContactBobID, claimed, "a claim leaves it")
	assert.EqualValues(t, fixtures.ContactAliceID, proven, "a proven Identify moves it")
}

// A token that does not stand binds nothing, and the call answers as for one that does.
func TestATokenThatDoesNotStandBindsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	bob := messagetoken.LinkIdentity{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactBobID}
	expired, err := env.Tracker.LinkIdentityToken(bob, time.Now().Add(-8*24*time.Hour))
	require.NoError(t, err)
	globex, err := env.Tracker.LinkIdentityToken(messagetoken.LinkIdentity{WorkspaceID: fixtures.GlobexID, ContactID: fixtures.ContactGlobexReaderID}, time.Now())
	require.NoError(t, err)
	forged, err := messagetoken.New(env.Cipher, "another-secret", "https://app.test", time.Now).LinkIdentityToken(bob, time.Now())
	require.NoError(t, err)
	unsubscribe, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactBobEmail, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactBobID,
	})
	require.NoError(t, err)
	confirm, err := env.Tracker.ConfirmURL(linktarget.Confirmation{Destination: fixtures.ContactBobEmail, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactBobID})
	require.NoError(t, err)
	origin := len(env.Tracker.Origin())

	for name, token := range map[string]string{
		"expired":          expired,
		"another's":        globex,
		"a bad signature":  forged,
		"an unsubscribe":   unsubscribe[origin+len("/e/u/"):],
		"a confirmation":   confirm[origin+len("/e/confirm/"):],
		"a gone Contact's": linkToken(t, env, 999999),
		"not a token":      "garbage",
	} {
		t.Run(name, func(t *testing.T) {
			presentToken(t, env.CollectAcme(t), fixtures.EventAnonymousFirstVisitorID, token)

			bound := visitorContact(t, env, fixtures.EventAnonymousFirstVisitorID)
			assert.Zero(t, bound)
		})
	}
}

// A request whose User-Agent names a known crawler binds nothing.
func TestALinkIdentityTokenFromACrawlerBindsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	crawler := env.CollectVia(t, collectapi.WithRequestEditor(testhelper.WithUserAgent("Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)")))

	presentToken(t, crawler, fixtures.EventAnonymousFirstVisitorID, linkToken(t, env, fixtures.ContactBobID))

	bound := visitorContact(t, env, fixtures.EventAnonymousFirstVisitorID)
	assert.Zero(t, bound)
}
