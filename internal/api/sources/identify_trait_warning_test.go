package sources_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Stark's Segment Event source is not declared server-only and its RudderStack one is (fixtures).
func TestAnIdentifyWithAnInvalidLocaleIsAcceptedAndLiveEventsNamesWhatWasLeftOut(t *testing.T) {
	for name, tc := range map[string]struct{ path, key string }{
		"public key":  {segmentPath, segmentKey},
		"server-only": {rudderPath, rudderKey},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			deliverOK(t, env, delivery{path: tc.path, key: tc.key, body: identifyOf(t, "user-kz", map[string]any{"traits": map[string]any{"locale": "kz"}})})

			c := starkContact(t, env, "user-kz")
			assert.Nil(t, c.Locale)
			attempt, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.SubjectID("user-kz")).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, "accepted", attempt.Outcome)
			assert.Equal(t, `Stored, with a warning: locale left out: got "kz", expected a BCP 47 language tag`, attempt.Reason)
		})
	}
}

func TestATraitLeftOutReadsInTheInstancesLanguageInLiveEvents(t *testing.T) {
	env := setup(t, testhelper.WithLocale(t, "es"))

	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: identifyOf(t, "user-kz", map[string]any{"traits": map[string]any{"locale": "kz"}})})

	reasons := liveReasons(t, env)
	expected := i18n.TIn(i18n.Spanish, i18n.WarningsLiveExpectedLocale, nil)
	leftOut := i18n.TIn(i18n.Spanish, i18n.WarningsLiveTraitLeftOut, map[string]any{"Trait": "locale", "Value": `"kz"`, "Expected": expected})
	stored := i18n.TIn(i18n.Spanish, i18n.WarningsLiveStored, map[string]any{"Warnings": leftOut})
	assert.Equal(t, []string{stored}, reasons)
}

// vouch-1's phone has a Confirmation (ConfirmationVouched1Phone).
func TestAReplacedPhonesConsentAndATraitLeftOutAreBothToldOfInLiveEvents(t *testing.T) {
	env := setup(t, mailAt(t, "stark.test"))

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, "vouch-1", map[string]any{"traits": map[string]any{"phone": "+14155559997", "locale": "kz"}})})

	attempt, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.SubjectID("vouch-1")).Only(t.Context())
	require.NoError(t, err)
	assert.Contains(t, attempt.Reason, "consent to texts")
	assert.Contains(t, attempt.Reason, `locale left out: got "kz"`)
}

// An Event source's payload holds no traits but the ones left out, whole where the reason cuts them.
func TestAnEventSourcesAttemptShowsAValueLeftOutWholeInItsPayload(t *testing.T) {
	env := setup(t)
	long := strings.Repeat("x", 300)

	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: identifyOf(t, "user-long", map[string]any{"traits": map[string]any{"firstName": long, "city": "London"}})})

	attempt, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.SubjectID("user-long")).Only(t.Context())
	require.NoError(t, err)
	assert.NotContains(t, attempt.Reason, long)
	assert.Equal(t, map[string]any{"firstName": long}, attempt.Payload["traits"])
}

// A platform may send a phone as a JSON number: without a "+" and a country code it names nobody for
// certain (ADR 0072).
func TestAnIdentifyWithAPhoneThatIsNotTextIsAcceptedAndLiveEventsNamesThePhone(t *testing.T) {
	for name, tc := range map[string]struct{ path, key string }{
		"public key":  {segmentPath, segmentKey},
		"server-only": {rudderPath, rudderKey},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			deliverOK(t, env, delivery{path: tc.path, key: tc.key, body: identifyOf(t, "user-numbered", map[string]any{"traits": map[string]any{"phone": 14155550100}})})

			c := starkContact(t, env, "user-numbered")
			assert.Nil(t, c.Phone)
			attempt, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.SubjectID("user-numbered")).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, "accepted", attempt.Outcome)
			assert.Equal(t, "Stored, with a warning: the phone was left out, since it is no phone number or lacks its country code", attempt.Reason)
		})
	}
}

func TestAnIdentifyWithANullPhoneNamesNothingInLiveEvents(t *testing.T) {
	env := setup(t)

	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: identifyOf(t, "user-null", map[string]any{"traits": map[string]any{"phone": nil}})})

	c := starkContact(t, env, "user-null")
	assert.Nil(t, c.Phone)
	attempt, err := scoped.New(env.DB, fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.SubjectID("user-null")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "accepted", attempt.Outcome)
	assert.Empty(t, attempt.Reason)
}

func TestAnIdentifyWithOnlyAPhoneThatIsNotTextIsRefusedAsOneWithoutAnIdentity(t *testing.T) {
	env := setup(t)
	before := starkContactIDs(t, env)

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: identifyOf(t, "", map[string]any{"traits": map[string]any{"phone": 14155550100}})})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	detail := problemOf(t, rec)
	after := starkContactIDs(t, env)
	outcomes := attemptOutcomes(t, env, "segment")
	assert.Contains(t, detail, "an identify needs a userId, an email or a phone")
	assert.Equal(t, before, after)
	assert.Equal(t, []string{"rejected"}, outcomes)
}

// Only a phone that is not text is left out (ADR 0072).
func TestAnIdentifyWithATextThatIsNoPhoneIsRefused(t *testing.T) {
	env := setup(t)
	before := starkContactIDs(t, env)

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: identifyOf(t, "user-typed", map[string]any{"traits": map[string]any{"phone": "call me"}})})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	after := starkContactIDs(t, env)
	outcomes := attemptOutcomes(t, env, "segment")
	assert.Equal(t, before, after)
	assert.Equal(t, []string{"rejected"}, outcomes)
}
