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
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/starttoken"
	"github.com/getsphericon/sphericon/ent/visitor"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// signed is an Identity token as the customer's server signs it.
func signed(t *testing.T, secret string, claims jwt.MapClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	require.NoError(t, err)
	return token
}

func identifyProven(t *testing.T, env *testhelper.TestEnv, in collectapi.CollectIdentifyInput) error {
	t.Helper()
	// test writes: the Identify with an Identity token is the operation under test of every caller: they assert the Contact keys and Visitor move it makes, or its refusal of a token that does not verify
	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), &in)
	return err
}

// A proven Identify (ADR 0171) is what Identify was for the customer's own code after a sign-in: it
// fills the Contact's keys, writes its attributes, moves the Visitor from another Contact and hands
// the Contact the chats the Visitor started, recording telegram.bound for each.
func TestAProvenIdentifyFillsKeysMovesTheVisitorAndHandsOverItsChats(t *testing.T) {
	env := testhelper.Setup(t)
	secret := fixtures.IdentitySecretAcmeSecret

	err := identifyProven(t, env, collectapi.CollectIdentifyInput{
		VisitorID:     fixtures.VisitorLiamVisitorID,
		Email:         collectapi.NewOptNilEmailAddress(fixtures.ContactBobEmail),
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, secret, jwt.MapClaims{"sub": "bob-1", "email": fixtures.ContactBobEmail, "exp": time.Now().Add(time.Hour).Unix()}))),
		Traits:        collectapi.NewOptNilJSONObject(collectapi.JSONObject{"firstName": jx.Raw(`"Robert"`)}),
	})
	require.NoError(t, err)

	bob := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactBobID)
	assert.Equal(t, "bob-1", lo.FromPtr(bob.SubjectID), "a proven key fills the Contact")
	assert.Equal(t, "Robert", lo.FromPtr(bob.FirstName))
	vis := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID(fixtures.VisitorLiamVisitorID)).OnlyX(t.Context())
	assert.EqualValues(t, fixtures.ContactBobID, lo.FromPtr(vis.ContactID), "the Visitor moves from Liam to Bob")
	chat := env.Unscoped.Binding.Query().Where(binding.Destination(fixtures.BindingAcmeChatLiamDeviceDestination)).OnlyX(t.Context())
	assert.EqualValues(t, fixtures.ContactBobID, lo.FromPtr(chat.ContactID), "the Visitor's chat is Bob's")
	assert.Nil(t, chat.VisitorID)
	bound := env.QueuedOne(t, systemevent.TelegramBound, map[string]any{"contactId": fixtures.ContactBobID})

	token := signed(t, secret, jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": time.Now().Add(time.Hour).Unix()})
	err = identifyProven(t, env, collectapi.CollectIdentifyInput{
		VisitorID:     fixtures.VisitorLiamVisitorID,
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(token)),
	})
	require.NoError(t, err)
	again := env.QueuedOne(t, systemevent.TelegramBound, map[string]any{"contactId": fixtures.ContactBobID})
	assert.Equal(t, bound.Envelope.ID, again.Envelope.ID, "handed over once")
}

func TestAProvenIdentifyMovesTheVisitorButLeavesEarlierEventsWithTheFirstContact(t *testing.T) {
	env := testhelper.Setup(t)
	const device = fixtures.EventAnonymousFirstVisitorID

	// test writes: the first Identify stitches the anonymous Event to Alice
	env.IdentifyVisitor(t, device, fixtures.ContactAliceEmail)
	first := visitorContact(t, env, device)
	stitched, err := env.Unscoped.Event.Get(t.Context(), fixtures.EventAnonymousFirstID)
	require.NoError(t, err)
	require.EqualValues(t, fixtures.ContactAliceID, first)
	require.EqualValues(t, fixtures.ContactAliceID, lo.FromPtr(stitched.ContactID))

	token := signed(t, fixtures.IdentitySecretAcmeSecret, jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": time.Now().Add(time.Hour).Unix()})
	err = identifyProven(t, env, collectapi.CollectIdentifyInput{
		VisitorID:     device,
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(token)),
	})
	require.NoError(t, err)

	bound := visitorContact(t, env, device)
	earlier, err := env.Unscoped.Event.Get(t.Context(), fixtures.EventAnonymousFirstID)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.ContactBobID, bound)
	assert.EqualValues(t, fixtures.ContactAliceID, lo.FromPtr(earlier.ContactID))
}

// A proven Identify comes through the browser's tracker: a trait of a Custom field the Workspace has
// not defined is dropped and declares nothing, whatever the token proves (ADR 0258).
func TestAProvenIdentifyDropsATraitOfAnUndefinedCustomFieldAndDeclaresNone(t *testing.T) {
	env := testhelper.Setup(t)

	err := identifyProven(t, env, collectapi.CollectIdentifyInput{
		VisitorID:     fixtures.VisitorLiamVisitorID,
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, fixtures.IdentitySecretAcmeSecret, jwt.MapClaims{"sub": "bob-1", "email": fixtures.ContactBobEmail, "exp": time.Now().Add(time.Hour).Unix()}))),
		Traits:        collectapi.NewOptNilJSONObject(collectapi.JSONObject{"firstName": jx.Raw(`"Robert"`), "plan_tier": jx.Raw(`"gold"`)}),
	})

	require.NoError(t, err)
	acme := env.DB.Scoped(fixtures.AcmeID)
	bob, err := acme.Contact().Get(t.Context(), fixtures.ContactBobID)
	require.NoError(t, err)
	assert.Equal(t, "Robert", lo.FromPtr(bob.FirstName), "a core attribute is written")
	assert.NotContains(t, bob.CustomFields, "plan_tier")
	declared, err := acme.CustomField().Query().Where(customfield.Key("plan_tier")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, declared)
}

// A token that does not verify refuses the Identify; it is never read as a claim.
func TestAnIdentityTokenThatDoesNotVerifyRefusesTheIdentify(t *testing.T) {
	env := testhelper.Setup(t)
	hour := time.Now().Add(time.Hour).Unix()
	bob := jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": hour}

	// Kramerica has no Identity secret: no token can verify against one.
	err := env.CollectWithKey(t, fixtures.KramericaCollectKey).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: "dev-x", IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, "idsec_never-generated", bob))),
	})
	testhelper.CollectRefusal(t, err, http.StatusBadRequest, "a Workspace with no Identity secret")

	secret := fixtures.IdentitySecretAcmeSecret
	for name, token := range map[string]string{
		"another secret": signed(t, "idsec_another", bob),
		"no expiry":      signed(t, secret, jwt.MapClaims{"email": fixtures.ContactBobEmail}),
		"expired":        signed(t, secret, jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": time.Now().Add(-time.Hour).Unix()}),
		"over a day":     signed(t, secret, jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": time.Now().Add(48 * time.Hour).Unix()}),
		"no key":         signed(t, secret, jwt.MapClaims{"exp": hour}),
		"not a token":    "garbage",
	} {
		err := identifyProven(t, env, collectapi.CollectIdentifyInput{VisitorID: "dev-x", IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(token))})
		testhelper.CollectRefusal(t, err, http.StatusBadRequest, name)
	}

	err = identifyProven(t, env, collectapi.CollectIdentifyInput{
		VisitorID:     "dev-x",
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
	env.AcmeTelegram(t)
	secret := fixtures.IdentitySecretAcmeSecret
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	_, err := env.CollectAcme(t).CollectTelegramStartLinksCreate(t.Context(), &collectapi.CollectTelegramStartLinkInput{
		VisitorID:     "dev-link",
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
	env.AcmeTelegram(t)
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	_, err := env.CollectAcme(t).CollectTelegramStartLinksCreate(t.Context(), &collectapi.CollectTelegramStartLinkInput{
		VisitorID:     "dev-forged",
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
	env.AcmeTelegram(t)
	secret := fixtures.IdentitySecretAcmeSecret
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	_, err := env.CollectAcme(t).CollectTelegramStartLinksCreate(t.Context(), &collectapi.CollectTelegramStartLinkInput{
		VisitorID:     "dev-stranger",
		IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, secret, jwt.MapClaims{"email": "stranger@example.com", "exp": time.Now().Add(time.Hour).Unix()}))),
	})
	require.NoError(t, err)

	tok := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).OnlyX(t.Context())
	vis := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID("dev-stranger")).OnlyX(t.Context())
	assert.Nil(t, tok.ContactID)
	assert.Equal(t, &vis.ID, tok.VisitorID, "the link is the Visitor's")
}

// A Workspace has no Identity secret until one is generated, and regenerating replaces it. Kramerica
// has none; its owner generates and then replaces it, and what the settings read is the secret last
// generated.
func TestAWorkspaceHasNoIdentitySecretUntilOneIsGeneratedAndRegeneratingReplacesIt(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.KramericaOwnerNewmanEmail)
	read := siteapi.SiteIdentitySecretGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.KramericaID)}
	regenerate := siteapi.SiteIdentitySecretRegenerateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.KramericaID)}

	none, err := owner.SiteIdentitySecretGet(t.Context(), read)
	require.NoError(t, err)
	assert.False(t, none.Secret.IsSet())

	// test writes: generating the first secret is what the test checks, a Workspace has none before it
	generated, err := owner.SiteIdentitySecretRegenerate(t.Context(), regenerate)
	require.NoError(t, err)
	first := generated.Secret.Or("")
	require.NotEmpty(t, first)
	got, err := owner.SiteIdentitySecretGet(t.Context(), read)
	require.NoError(t, err)
	assert.Equal(t, first, got.Secret.Or(""), "the settings read the generated secret")

	// test writes: regenerating is what the test checks, the secret read afterwards is the new one
	replaced, err := owner.SiteIdentitySecretRegenerate(t.Context(), regenerate)
	require.NoError(t, err)
	assert.NotEqual(t, first, replaced.Secret.Or(""), "regenerating replaces the secret")
	got, err = owner.SiteIdentitySecretGet(t.Context(), read)
	require.NoError(t, err)
	assert.Equal(t, replaced.Secret.Or(""), got.Secret.Or(""))
}

// The Identity secret is read by owners and admins only.
func TestTheIdentitySecretIsReadByOwnersAndAdminsOnly(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteIdentitySecretGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

	owner, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIdentitySecretGet(t.Context(), params)
	require.NoError(t, err)
	assert.Equal(t, fixtures.IdentitySecretAcmeSecret, owner.Secret.Or(""))
	admin, err := env.SiteActor(t, fixtures.AdminAliceEmail).SiteIdentitySecretGet(t.Context(), params)
	require.NoError(t, err)
	assert.Equal(t, fixtures.IdentitySecretAcmeSecret, admin.Secret.Or(""))

	_, err = env.SiteActor(t, fixtures.MemberMaryEmail).SiteIdentitySecretGet(t.Context(), params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}
