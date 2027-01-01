package collect_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/scoped"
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

// fakeProvenIdentifyForm is an Identify of the device that sends nothing but an Identity token signed with
// secret over claims, good for an hour.
func fakeProvenIdentifyForm(t *testing.T, secret string, claims jwt.MapClaims) *collectapi.CollectIdentifyInput {
	t.Helper()
	if _, ok := claims["exp"]; !ok {
		claims["exp"] = time.Now().Add(time.Hour).Unix()
	}
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.Email = collectapi.OptNilEmailAddress{}
	form.IdentityToken = collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, secret, claims)))
	return form
}

// A proven Identify (ADR 0171) is what Identify was for the customer's own code after a sign-in: it
// fills the Contact's keys, writes its attributes, moves the Visitor from another Contact and hands
// the Contact the chats the Visitor started, recording telegram.bound for each.
func TestAProvenIdentifyFillsKeysMovesTheVisitorAndHandsOverItsChats(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeProvenIdentifyForm(t, fixtures.IdentitySecretAcmeSecret, jwt.MapClaims{"sub": "bob-1", "email": fixtures.ContactBobEmail})
	form.VisitorID = fixtures.VisitorLiamVisitorID
	form.Email = collectapi.NewOptNilEmailAddress(fixtures.ContactBobEmail)
	form.Traits = collectapi.NewOptNilJSONObject(collectapi.JSONObject{"firstName": jx.Raw(`"Robert"`)})

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	bob := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactBobID)
	assert.Equal(t, new("bob-1"), bob.SubjectID, "a proven key fills the Contact")
	assert.Equal(t, new("Robert"), bob.FirstName)
	vis := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID(fixtures.VisitorLiamVisitorID)).OnlyX(t.Context())
	assert.Equal(t, new(int64(fixtures.ContactBobID)), vis.ContactID, "the Visitor moves from Liam to Bob")
	chat := env.Unscoped.Binding.Query().Where(binding.Destination(fixtures.BindingAcmeChatLiamDeviceDestination)).OnlyX(t.Context())
	assert.Equal(t, new(int64(fixtures.ContactBobID)), chat.ContactID, "the Visitor's chat is Bob's")
	assert.Nil(t, chat.VisitorID)
	env.QueuedOne(t, systemevent.TelegramBound, map[string]any{"contactId": fixtures.ContactBobID})
}

// A retried proven Identify announces no chat a second time: the device is the Contact's already and
// its chat was handed over.
func TestARepeatedProvenIdentifyHandsAChatOverOnce(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeProvenIdentifyForm(t, fixtures.IdentitySecretTrailheadSecret, jwt.MapClaims{"email": fixtures.ContactTrailheadBoundEmail})
	form.VisitorID = fixtures.VisitorTrailheadBoundVisitorID

	err := env.CollectWithKey(t, fixtures.TrailheadCollectKey).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	announced := env.QueuedEnvelopes(t, systemevent.TelegramBound)
	assert.Empty(t, announced)
}

// The export fixtures' laptop is another Contact's, with an Event of that Contact.
func TestAProvenIdentifyMovesTheVisitorButLeavesEarlierEventsWithTheFirstContact(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeProvenIdentifyForm(t, fixtures.IdentitySecretAcmeSecret, jwt.MapClaims{"email": fixtures.ContactBobEmail})
	form.VisitorID = fixtures.EventExportCustomVisitorID

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	bound := visitorContact(t, env, fixtures.AcmeID, fixtures.EventExportCustomVisitorID)
	assert.Equal(t, int64(fixtures.ContactBobID), bound)
	earlier := env.Unscoped.Event.GetX(t.Context(), fixtures.EventExportCustomID)
	assert.Equal(t, new(int64(fixtures.ContactExportSubjectID)), earlier.ContactID)
}

// A proven Identify comes through the browser's tracker: a trait of a Custom field the Workspace has
// not defined is dropped and declares nothing, whatever the token proves (ADR 0258).
func TestAProvenIdentifyDropsATraitOfAnUndefinedCustomFieldAndDeclaresNone(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeProvenIdentifyForm(t, fixtures.IdentitySecretAcmeSecret, jwt.MapClaims{"sub": "bob-1", "email": fixtures.ContactBobEmail})
	form.Traits = collectapi.NewOptNilJSONObject(collectapi.JSONObject{"firstName": jx.Raw(`"Robert"`), "plan_tier": jx.Raw(`"gold"`)})

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	bob, err := acme.Contact().Get(t.Context(), fixtures.ContactBobID)
	require.NoError(t, err)
	assert.Equal(t, new("Robert"), bob.FirstName, "a core attribute is written")
	assert.NotContains(t, bob.CustomFields, "plan_tier")
	declared, err := acme.CustomField().Query().Where(customfield.Key("plan_tier")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, declared)
}

// A token that does not verify refuses the Identify; it is never read as a claim.
func TestAnIdentityTokenThatDoesNotVerifyRefusesTheIdentify(t *testing.T) {
	hour := time.Now().Add(time.Hour).Unix()
	bob := func() jwt.MapClaims { return jwt.MapClaims{"email": fixtures.ContactBobEmail, "exp": hour} }
	secret := fixtures.IdentitySecretAcmeSecret
	for name, tc := range map[string]struct {
		key, token string
		email      collectapi.OptNilEmailAddress
	}{
		// Kramerica has no Identity secret: no token can verify against one.
		"a Workspace with no Identity secret": {key: fixtures.KramericaCollectKey, token: signed(t, "idsec_never-generated", bob())},
		"another secret":                      {key: fixtures.AcmeCollectKey, token: signed(t, "idsec_another", bob())},
		"another Workspace's secret":          {key: fixtures.AcmeCollectKey, token: signed(t, fixtures.IdentitySecretStarkSecret, bob())},
		"no expiry":                           {key: fixtures.AcmeCollectKey, token: signed(t, secret, jwt.MapClaims{"email": fixtures.ContactBobEmail})},
		"expired": {key: fixtures.AcmeCollectKey, token: signed(t, secret, jwt.MapClaims{
			"email": fixtures.ContactBobEmail, "exp": time.Now().Add(-time.Hour).Unix(),
		})},
		"over a day": {key: fixtures.AcmeCollectKey, token: signed(t, secret, jwt.MapClaims{
			"email": fixtures.ContactBobEmail, "exp": time.Now().Add(48 * time.Hour).Unix(),
		})},
		"no key":                         {key: fixtures.AcmeCollectKey, token: signed(t, secret, jwt.MapClaims{"exp": hour})},
		"not a token":                    {key: fixtures.AcmeCollectKey, token: "garbage"},
		"a key the token does not prove": {key: fixtures.AcmeCollectKey, token: signed(t, secret, bob()), email: collectapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail)},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := fakeCollectIdentifyForm(gofakeit.New(1))
			form.Email = tc.email
			form.IdentityToken = collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(tc.token))

			err := env.CollectWithKey(t, tc.key).CollectIdentifyCreate(t.Context(), form)

			testhelper.CollectRefusal(t, err, http.StatusBadRequest)
			seen := env.Unscoped.Visitor.Query().Where(visitor.VisitorID(form.VisitorID)).ExistX(t.Context())
			assert.False(t, seen, "a refused Identify sees no Visitor")
		})
	}
}

// The tracker's start link with a token that proves a Contact is that Contact's: the chat that starts
// with it is the Contact's at once.
func TestAStartLinkWithAnIdentityTokenIsTheProvenContacts(t *testing.T) {
	env := testhelper.Setup(t)
	collectAcmeBot(env)
	form := fakeCollectStartLinkForm(gofakeit.New(1))
	form.IdentityToken = collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, fixtures.IdentitySecretAcmeSecret, jwt.MapClaims{
		"email": fixtures.ContactBobEmail, "exp": time.Now().Add(time.Hour).Unix(),
	})))
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	// test writes: the start link is the operation under test: its Contact or Visitor is asserted
	_, err := env.CollectAcme(t).CollectTelegramStartLinksCreate(t.Context(), form)

	require.NoError(t, err)
	issued := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).OnlyX(t.Context())
	assert.Equal(t, new(int64(fixtures.ContactBobID)), issued.ContactID)
	assert.Nil(t, issued.VisitorID)
}

// A start link whose token does not verify is refused, and no link is issued: the token is never
// read as a claim, nor dropped for the Visitor's link.
func TestAStartLinkWithAnIdentityTokenThatDoesNotVerifyIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	collectAcmeBot(env)
	form := fakeCollectStartLinkForm(gofakeit.New(1))
	form.IdentityToken = collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, "idsec_another", jwt.MapClaims{
		"email": fixtures.ContactBobEmail, "exp": time.Now().Add(time.Hour).Unix(),
	})))
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	// test writes: the start link is the operation under test: its refusal is asserted
	_, err := env.CollectAcme(t).CollectTelegramStartLinksCreate(t.Context(), form)

	testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	issued := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).IDsX(t.Context())
	assert.Empty(t, issued, "no link is issued")
	seen := env.Unscoped.Visitor.Query().Where(visitor.VisitorID(form.VisitorID)).ExistX(t.Context())
	assert.False(t, seen, "a refused link sees no Visitor")
}

// A start link whose token verifies but proves no Contact the Workspace has is the Visitor's.
func TestAStartLinkWithAnIdentityTokenOfNoContactIsTheVisitors(t *testing.T) {
	env := testhelper.Setup(t)
	collectAcmeBot(env)
	form := fakeCollectStartLinkForm(gofakeit.New(1))
	form.IdentityToken = collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(signed(t, fixtures.IdentitySecretAcmeSecret, jwt.MapClaims{
		"email": "stranger@example.com", "exp": time.Now().Add(time.Hour).Unix(),
	})))
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	// test writes: the start link is the operation under test: its Contact or Visitor is asserted
	_, err := env.CollectAcme(t).CollectTelegramStartLinksCreate(t.Context(), form)

	require.NoError(t, err)
	issued := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).OnlyX(t.Context())
	vis := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID(form.VisitorID)).OnlyX(t.Context())
	assert.Nil(t, issued.ContactID)
	assert.Equal(t, &vis.ID, issued.VisitorID, "the link is the Visitor's")
}

// A Workspace has no Identity secret until one is generated. Kramerica has none.
func TestAWorkspaceHasNoIdentitySecretUntilOneIsGenerated(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.KramericaOwnerNewmanEmail)
	params := siteapi.SiteIdentitySecretGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.KramericaID)}

	settings, err := owner.SiteIdentitySecretGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, settings.Secret.IsSet())
}

// The first secret of a Workspace and the replacement of one are both stored as the secret answered.
func TestGeneratingAnIdentitySecretStoresTheSecretItAnswers(t *testing.T) {
	for name, tc := range map[string]struct {
		owner       string
		workspaceID int64
		replaced    string
	}{
		"the first":     {owner: fixtures.KramericaOwnerNewmanEmail, workspaceID: fixtures.KramericaID},
		"a replacement": {owner: fixtures.OwnerJohnEmail, workspaceID: fixtures.AcmeID, replaced: fixtures.IdentitySecretAcmeSecret},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, tc.owner)
			params := siteapi.SiteIdentitySecretRegenerateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](tc.workspaceID)}

			// test writes: generating the secret is the operation under test
			settings, err := owner.SiteIdentitySecretRegenerate(t.Context(), params)

			require.NoError(t, err)
			answered := settings.Secret.Or("")
			assert.NotEmpty(t, answered)
			assert.NotEqual(t, tc.replaced, answered)
			row, err := scoped.New(env.DB, tc.workspaceID).IdentitySecret().Query().Only(t.Context())
			require.NoError(t, err)
			stored, err := env.Cipher.Decrypt(row.SecretEncrypted)
			require.NoError(t, err)
			assert.Equal(t, answered, string(stored))
		})
	}
}

// The Identity secret is read by owners and admins only.
func TestTheIdentitySecretIsReadByOwnersAndAdmins(t *testing.T) {
	for name, email := range map[string]string{"the owner": fixtures.OwnerJohnEmail, "an admin": fixtures.AdminAliceEmail} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			actor := env.SiteActor(t, email)
			params := siteapi.SiteIdentitySecretGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

			settings, err := actor.SiteIdentitySecretGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, fixtures.IdentitySecretAcmeSecret, settings.Secret.Or(""))
		})
	}
}

func TestTheIdentitySecretIsNotReadByAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteIdentitySecretGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

	_, err := mary.SiteIdentitySecretGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}
