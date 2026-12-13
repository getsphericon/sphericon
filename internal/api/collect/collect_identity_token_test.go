package collect_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/starttoken"
	"github.com/getsphericon/sphericon/ent/visitor"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// identitySecret generates Acme's Identity secret as its owner does, in the settings.
func identitySecret(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	res, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIdentitySecretRegenerate(t.Context(),
		siteapi.SiteIdentitySecretRegenerateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	secret, ok := res.Secret.Get()
	require.True(t, ok)
	return secret
}

// signed is an Identity token as the customer's server signs it.
func signed(t *testing.T, secret string, claims jwt.MapClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	require.NoError(t, err)
	return token
}

func identifyProven(t *testing.T, env *testhelper.TestEnv, in collectapi.CollectIdentifyInput) error {
	t.Helper()
	_, err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), &in)
	return err
}

// A proven Identify (ADR 0171) is what Identify was for the customer's own code after a sign-in: it
// fills the Contact's keys, writes its attributes, moves the Visitor from another Contact and hands
// the Contact the chats the Visitor started, recording telegram.bound for each.
func TestAProvenIdentifyFillsKeysMovesTheVisitorAndHandsOverItsChats(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.MakeDefaultTelegram(t, bot)
	secret := identitySecret(t, env)
	env.IdentifyVisitor(t, "dev-proven", fixtures.ContactAliceEmail)
	env.StartTelegram(t, bot, 1, 6101, startLink(t, env, "dev-proven").URL)

	err := identifyProven(t, env, collectapi.CollectIdentifyInput{
		VisitorId:     "dev-proven",
		Email:         collectapi.NewOptNilEmailAddress(fixtures.ContactBobEmail),
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, secret, jwt.MapClaims{"sub": "bob-1", "email": fixtures.ContactBobEmail, "exp": time.Now().Add(time.Hour).Unix()}))),
		Traits:        collectapi.NewOptNilJsonObject(collectapi.JsonObject{"firstName": jx.Raw(`"Robert"`)}),
	})
	require.NoError(t, err)

	bob := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactBobID)
	assert.Equal(t, "bob-1", lo.FromPtr(bob.SubjectID), "a proven key fills the Contact")
	assert.Equal(t, "Robert", lo.FromPtr(bob.FirstName))
	vis := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID("dev-proven")).OnlyX(t.Context())
	assert.EqualValues(t, fixtures.ContactBobID, lo.FromPtr(vis.ContactID), "the Visitor moves from Alice to Bob")
	chat := env.Unscoped.Binding.Query().Where(binding.Destination("6101")).OnlyX(t.Context())
	assert.EqualValues(t, fixtures.ContactBobID, lo.FromPtr(chat.ContactID), "the Visitor's chat is Bob's")
	assert.Nil(t, chat.VisitorID)
	bound := env.QueuedOne(t, systemevent.TelegramBound, map[string]any{"contactId": fixtures.ContactBobID})

	token := signed(t, secret, jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": time.Now().Add(time.Hour).Unix()})
	err = identifyProven(t, env, collectapi.CollectIdentifyInput{
		VisitorId:     "dev-proven",
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(token)),
	})
	require.NoError(t, err)
	again := env.QueuedOne(t, systemevent.TelegramBound, map[string]any{"contactId": fixtures.ContactBobID})
	assert.Equal(t, bound.Envelope.ID, again.Envelope.ID, "handed over once")
}

// A token that does not verify refuses the Identify; it is never read as a claim.
func TestAnIdentityTokenThatDoesNotVerifyRefusesTheIdentify(t *testing.T) {
	env := testhelper.Setup(t)
	hour := time.Now().Add(time.Hour).Unix()
	bob := jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": hour}
	env.Unscoped.IdentitySecret.DeleteOneID(fixtures.IdentitySecretAcmeID).ExecX(t.Context())

	err := identifyProven(t, env, collectapi.CollectIdentifyInput{
		VisitorId: "dev-x", IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, "idsec_never-generated", bob))),
	})
	testhelper.CollectRefusal(t, err, http.StatusBadRequest, "a Workspace with no Identity secret")

	secret := identitySecret(t, env)
	for name, token := range map[string]string{
		"another secret": signed(t, "idsec_another", bob),
		"no expiry":      signed(t, secret, jwt.MapClaims{"email": fixtures.ContactBobEmail}),
		"expired":        signed(t, secret, jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": time.Now().Add(-time.Hour).Unix()}),
		"over a day":     signed(t, secret, jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": time.Now().Add(48 * time.Hour).Unix()}),
		"no key":         signed(t, secret, jwt.MapClaims{"exp": hour}),
		"not a token":    "garbage",
	} {
		err := identifyProven(t, env, collectapi.CollectIdentifyInput{VisitorId: "dev-x", IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(token))})
		testhelper.CollectRefusal(t, err, http.StatusBadRequest, name)
	}

	err = identifyProven(t, env, collectapi.CollectIdentifyInput{
		VisitorId:     "dev-x",
		Email:         collectapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, secret, bob))),
	})
	testhelper.CollectRefusal(t, err, http.StatusBadRequest, "a key the token does not prove")
	assert.False(t, env.Unscoped.Visitor.Query().Where(visitor.VisitorID("dev-x")).ExistX(t.Context()), "a refused Identify sees no Visitor")
}

// The tracker's start link with a token that proves a Contact is that Contact's: the chat that starts
// with it is the Contact's at once.
func TestAStartLinkWithAnIdentityTokenIsTheProvenContacts(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.MakeDefaultTelegram(t, bot)
	secret := identitySecret(t, env)
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	_, err := env.CollectAcme(t).CollectTelegramStartLinksCreate(t.Context(), &collectapi.CollectTelegramStartLinkInput{
		VisitorId:     "dev-link",
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, secret, jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": time.Now().Add(time.Hour).Unix()}))),
	})
	require.NoError(t, err)

	tok := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).OnlyX(t.Context())
	assert.EqualValues(t, fixtures.ContactBobID, lo.FromPtr(tok.ContactID))
	assert.Nil(t, tok.VisitorID)
}

// A start link whose token does not verify is refused, and no link is issued: the token is never
// read as a claim, nor dropped for the Visitor's link.
func TestAStartLinkWithAnIdentityTokenThatDoesNotVerifyIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.MakeDefaultTelegram(t, bot)
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	_, err := env.CollectAcme(t).CollectTelegramStartLinksCreate(t.Context(), &collectapi.CollectTelegramStartLinkInput{
		VisitorId:     "dev-forged",
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, "idsec_another", jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": time.Now().Add(time.Hour).Unix()}))),
	})

	testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	issued := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).IDsX(t.Context())
	assert.Empty(t, issued, "no link is issued")
	assert.False(t, env.Unscoped.Visitor.Query().Where(visitor.VisitorID("dev-forged")).ExistX(t.Context()), "a refused link sees no Visitor")
}

// A start link whose token verifies but proves no Contact the Workspace has is the Visitor's.
func TestAStartLinkWithAnIdentityTokenOfNoContactIsTheVisitors(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.MakeDefaultTelegram(t, bot)
	secret := identitySecret(t, env)
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	_, err := env.CollectAcme(t).CollectTelegramStartLinksCreate(t.Context(), &collectapi.CollectTelegramStartLinkInput{
		VisitorId:     "dev-stranger",
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, secret, jwt.MapClaims{"email": "stranger@example.com", "exp": time.Now().Add(time.Hour).Unix()}))),
	})
	require.NoError(t, err)

	tok := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).OnlyX(t.Context())
	vis := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID("dev-stranger")).OnlyX(t.Context())
	assert.Nil(t, tok.ContactID)
	assert.Equal(t, &vis.ID, tok.VisitorID, "the link is the Visitor's")
}

// The Identity secret is read and regenerated by owners and admins only; a Workspace has none until
// one is generated, and regenerating replaces it.
func TestTheIdentitySecretIsAnOwnersAndAdminsAndRegeneratingReplacesIt(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteIdentitySecretGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	env.Unscoped.IdentitySecret.DeleteOneID(fixtures.IdentitySecretAcmeID).ExecX(t.Context())

	none, err := owner.SiteIdentitySecretGet(t.Context(), params)
	require.NoError(t, err)
	assert.False(t, none.Secret.IsSet())

	first := identitySecret(t, env)
	read, err := env.SiteActor(t, fixtures.AdminAliceEmail).SiteIdentitySecretGet(t.Context(), params)
	require.NoError(t, err)
	assert.Equal(t, first, read.Secret.Or(""))
	regenerated := identitySecret(t, env)
	assert.NotEqual(t, first, regenerated)

	_, err = env.SiteActor(t, fixtures.MemberMaryEmail).SiteIdentitySecretGet(t.Context(), params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}
