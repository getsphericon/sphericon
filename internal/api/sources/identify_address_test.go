package sources_test

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/ent/visitor"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// sqConfirmerRudderKey is the Key of SqConfirmer's server-only RudderStack Event source.
const sqConfirmerRudderKey = "omes_sqconfirmrud_sq-confirmer-rudder-secret-0000000000000"

// identifyBody is an Identify of user-1 whose traits are the given ones.
func identifyBody(t *testing.T, traits map[string]any) string {
	t.Helper()
	return identifyOf(t, "user-1", map[string]any{"traits": traits})
}

// identifyOf is an Identify of userID whose message also carries the given fields (traits, context).
func identifyOf(t *testing.T, userID string, fields map[string]any) string {
	t.Helper()
	message := map[string]any{
		"type": "identify", "userId": userID, "anonymousId": anonymousID, "messageId": "msg-address",
		"originalTimestamp": "2026-12-11T11:10:00.000Z", "timestamp": "2026-12-11T11:10:00.000Z",
	}
	maps.Copy(message, fields)
	raw, err := json.Marshal(message)
	require.NoError(t, err)
	return string(raw)
}

// ADR 0265: a server-only Event source's Identify replaces the email and phone of the Contact its
// userId finds; a public-key one only fills.
func TestAnIdentifyThroughAServerOnlyEventSourceReplacesTheEmailAndPhoneAndAPublicKeyOneDoesNot(t *testing.T) {
	for name, tc := range map[string]struct {
		path, key, email, phone string
	}{
		"server-only": {rudderPath, rudderKey, "new-address@stark.test", "+14155559998"},
		"public key":  {segmentPath, segmentKey, fixtures.ContactStarkFullEmail, fixtures.ContactStarkFullPhone},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t, mailAt(t, "stark.test"))

			deliverOK(t, env, delivery{path: tc.path, key: tc.key, body: identifyBody(t, map[string]any{"email": "new-address@stark.test", "phone": "+14155559998"})})
			c := starkContact(t, env, "user-1")
			assert.Equal(t, tc.email, c.Email.String())
			assert.Equal(t, tc.phone, *c.Phone)
		})
	}
}

// The new address another Contact holds is left out; the message is still stored with its other
// traits and its Visitor binding.
func TestAnIdentifyWhoseNewAddressAnotherContactHoldsIsStoredWithoutIt(t *testing.T) {
	env := setup(t, mailAt(t, "stark.test"))

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyBody(t, map[string]any{"email": fixtures.ContactStarkManualEmail, "firstName": "Kept"})})
	c := starkContact(t, env, "user-1")
	assert.Equal(t, fixtures.ContactStarkFullEmail, c.Email.String())
	assert.Equal(t, "Kept", *c.FirstName)
	manual, err := scoped.New(env.DB, fixtures.StarkID).Contact().Get(t.Context(), fixtures.ContactStarkManualID)
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactStarkManualEmail, manual.Email.String())
	v, err := scoped.New(env.DB, fixtures.StarkID).Visitor().Query().Where(visitor.VisitorID(anonymousID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, c.ID, *v.ContactID)
}

// A newEmail trait is an ordinary Custom field and changes no address.
func TestANewEmailTraitIsACustomFieldAndChangesNoAddress(t *testing.T) {
	env := setup(t, mailAt(t, "stark.test"))

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyBody(t, map[string]any{"newEmail": "new-address@stark.test"})})
	c := starkContact(t, env, "user-1")
	assert.Equal(t, fixtures.ContactStarkFullEmail, c.Email.String())
	assert.Equal(t, "new-address@stark.test", c.CustomFields["newEmail"])
}

// optedOutSources are the Sending sources the Unsubscribes of an address in Stark are of.
func optedOutSources(t *testing.T, env *testhelper.TestEnv, address string) []string {
	t.Helper()
	sources, err := scoped.New(env.DB, fixtures.StarkID).Unsubscribe().Query().
		Where(unsubscribe.DestinationEQ(address)).Select(unsubscribe.FieldSendingSource).Strings(t.Context())
	require.NoError(t, err)
	return sources
}

// ADR 0265: the new address of a Contact an Identify through a server-only Event source moves is
// opted out from the Sending sources the old address was, as the editor's change does.
func TestAnIdentifyThatMovesTheAddressLeavesTheNewAddressOptedOutFromTheSameSources(t *testing.T) {
	env := setup(t, mailAt(t, "stark.test"))

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, "mover-1", map[string]any{"traits": map[string]any{"email": "moved@stark.test"}})})

	c := starkContact(t, env, "mover-1")
	moved := optedOutSources(t, env, "moved@stark.test")
	old := optedOutSources(t, env, fixtures.ContactStarkMoverEmail)
	assert.Equal(t, int64(fixtures.ContactStarkMoverID), c.ID)
	assert.ElementsMatch(t, []string{"broadcasts", "everything"}, moved)
	assert.ElementsMatch(t, []string{"broadcasts", "everything"}, old, "the old address keeps its own")
}

// A RudderStack Identify whose email is only in context.traits replaces the address too.
func TestAnIdentifyWithTheNewEmailInContextTraitsReplacesTheAddress(t *testing.T) {
	env := setup(t, mailAt(t, "stark.test"))

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, "mover-1", map[string]any{
		"context": map[string]any{"traits": map[string]any{"email": "Context.Moved@stark.test"}},
	})})

	c := starkContact(t, env, "mover-1")
	moved := optedOutSources(t, env, "context.moved@stark.test")
	assert.Equal(t, "context.moved@stark.test", c.Email.String())
	assert.ElementsMatch(t, []string{"broadcasts", "everything"}, moved)
}

// ADR 0274, ADR 0428: an Identify that replaces the address of a Contact who confirmed, in a Workspace
// that sends marketing email only to a Verified address, moves the consent to the new address, which gets
// marketing once it is verified.
func TestAnIdentifyThatReplacesAConfirmedAddressCarriesTheConsentAndNotTheVerification(t *testing.T) {
	env := setup(t, mailAt(t, "sqconfirmer.test"))
	s := scoped.New(env.DB, fixtures.SqConfirmerID)
	check := eligibility.CheckInput{Channel: channels.Email, Destination: "moved@sqconfirmer.test", Mode: eligibility.Marketing(sendingsource.Broadcasts())}
	before, err := eligibility.New().Check(t.Context(), s, check)
	require.NoError(t, err)
	require.Equal(t, skipreason.AddressNotVerified, before.Reason)

	deliverOK(t, env, delivery{path: rudderPath, key: sqConfirmerRudderKey, body: identifyOf(t, "sq-confirmed", map[string]any{"traits": map[string]any{"email": "moved@sqconfirmer.test"}})})

	after, err := eligibility.New().Check(t.Context(), s, check)
	require.NoError(t, err)
	assert.Equal(t, eligibility.Decision{Reason: skipreason.AddressNotVerified}, after)
	carried, err := s.Confirmation().Query().Where(confirmation.Destination("moved@sqconfirmer.test")).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, carried, "the consent follows the person")
}

// ADR 0274: consent to texts is for a number. An Identify through a server-only Event source that
// replaces a confirmed phone is stored and says in Live Events that the new number has no consent; one
// that replaces an unconfirmed phone says nothing.
func TestAnIdentifyThatReplacesAConfirmedPhoneWarnsInLiveEvents(t *testing.T) {
	for name, tc := range map[string]struct {
		subject string
		warned  bool
	}{
		// vouch-1's phone has a Confirmation (ConfirmationVouched1Phone), vouch-2's has none.
		"a confirmed phone":  {subject: "vouch-1", warned: true},
		"an unconfirmed one": {subject: "vouch-2", warned: false},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t, mailAt(t, "stark.test"))
			deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, tc.subject, map[string]any{"traits": map[string]any{"phone": "+14155559997"}})})

			stored := starkContact(t, env, tc.subject)
			assert.Equal(t, "+14155559997", lo.FromPtr(stored.Phone), "the message is stored")
			attempt, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, "accepted", attempt.Outcome)
			assert.Equal(t, tc.warned, strings.Contains(attempt.Reason, "consent to texts"), attempt.Reason)
		})
	}
}

// ADR 0274: the tracker's proven Identify (an Identity token) replaces a phone as a server-only Event source's does,
// and says so in Live Events in the same words when the number it replaced had consent to texts.
func TestAProvenTrackerIdentifyThatReplacesAConfirmedPhoneWarnsInLiveEvents(t *testing.T) {
	for name, tc := range map[string]struct {
		subject string
		warned  bool
	}{
		// vouch-1's phone has a Confirmation (ConfirmationVouched1Phone), vouch-2's has none.
		"a confirmed phone":  {subject: "vouch-1", warned: true},
		"an unconfirmed one": {subject: "vouch-2", warned: false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
				"sub": tc.subject, "phone": "+14155559997", "exp": time.Now().Add(time.Minute).Unix(),
			}).SignedString([]byte(fixtures.IdentitySecretStarkSecret))
			require.NoError(t, err)

			// test writes: the proven Identify is the operation under test
			err = env.CollectWithKey(t, fixtures.StarkCollectKey).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
				VisitorID: "dev-phone-" + tc.subject, IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(token)),
			})
			require.NoError(t, err)

			stored := starkContact(t, env, tc.subject)
			assert.Equal(t, "+14155559997", lo.FromPtr(stored.Phone), "the message is stored")
			attempt, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, "accepted", attempt.Outcome)
			assert.Equal(t, tc.warned, strings.Contains(attempt.Reason, "consent to texts"), attempt.Reason)
		})
	}
}

func TestAServerOnlyIdentifyLeavesOutATakenEmailAndExplainsItInLiveEvents(t *testing.T) {
	env := setup(t, mailAt(t, "stark.test"))
	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, "vouch-5", map[string]any{"traits": map[string]any{"email": fixtures.ContactStarkManualEmail, "firstName": "Kept", "membership": "gold"}})})
	got := starkContact(t, env, "vouch-5")
	assert.Nil(t, got.Email)
	assert.Equal(t, "Kept", lo.FromPtr(got.FirstName))
	assert.Equal(t, "gold", got.CustomFields["membership"])
	assertTakenEmailNote(t, env, trackingattempt.SubjectID("vouch-5"))
}

func TestAProvenIdentifyLeavesOutATakenEmailAndExplainsItInLiveEvents(t *testing.T) {
	env := testhelper.Setup(t)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "vouch-5", "phone": "+14155559997", "email": fixtures.ContactAddress2OtherEmail, "exp": time.Now().Add(time.Minute).Unix(),
	}).SignedString([]byte(fixtures.IdentitySecretStarkSecret))
	require.NoError(t, err)
	// test writes: the proven Identify must keep the free phone and explain the omitted email.
	err = env.CollectWithKey(t, fixtures.StarkCollectKey).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: "dev-key-taken", IdentityToken: collectapi.NewOptNilIdentityToken(collectapi.IdentityToken(token)),
	})
	require.NoError(t, err)
	got := starkContact(t, env, "vouch-5")
	assert.Nil(t, got.Email)
	assert.Equal(t, "+14155559997", lo.FromPtr(got.Phone))
	assertTakenEmailNote(t, env, trackingattempt.VisitorID("dev-key-taken"))
}

func assertTakenEmailNote(t *testing.T, env *testhelper.TestEnv, by predicate.TrackingAttempt) {
	t.Helper()
	attempt, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Where(by).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "accepted", attempt.Outcome)
	assert.Contains(t, attempt.Reason, "email was left out")
}
