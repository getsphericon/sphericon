package sources_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/fixtures"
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
			attempt, err := env.DB.Scoped(fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.SubjectID("user-kz")).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, "accepted", attempt.Outcome)
			assert.Equal(t, `Stored, with a warning: locale left out: got "kz", expected a BCP 47 language tag`, attempt.Reason)
		})
	}
}

func TestATraitLeftOutReadsInTheInstancesLanguageInLiveEvents(t *testing.T) {
	env := setup(t, testhelper.WithLocale(t, "ru"))

	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: identifyOf(t, "user-kz", map[string]any{"traits": map[string]any{"locale": "kz"}})})

	reasons := liveReasons(t, env)
	assert.Equal(t, []string{`сохранено с предупреждением: атрибут locale пропущен: получено "kz", ожидается языковой тег BCP 47`}, reasons)
}

// vouch-1's phone has a Confirmation (ConfirmationVouched1Phone).
func TestAReplacedPhonesConsentAndATraitLeftOutAreBothToldOfInLiveEvents(t *testing.T) {
	env := setup(t, mailAt(t, "stark.test"))

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: identifyOf(t, "vouch-1", map[string]any{"traits": map[string]any{"phone": "+14155559997", "locale": "kz"}})})

	attempt, err := env.DB.Scoped(fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.SubjectID("vouch-1")).Only(t.Context())
	require.NoError(t, err)
	assert.Contains(t, attempt.Reason, "consent to texts")
	assert.Contains(t, attempt.Reason, `locale left out: got "kz"`)
}

// An Event source's payload holds no traits but the ones left out, whole where the reason cuts them.
func TestAnEventSourcesAttemptShowsAValueLeftOutWholeInItsPayload(t *testing.T) {
	env := setup(t)
	long := strings.Repeat("x", 300)

	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: identifyOf(t, "user-long", map[string]any{"traits": map[string]any{"firstName": long, "city": "London"}})})

	attempt, err := env.DB.Scoped(fixtures.StarkID).TrackingAttempt().Query().Where(trackingattempt.SubjectID("user-long")).Only(t.Context())
	require.NoError(t, err)
	assert.NotContains(t, attempt.Reason, long)
	assert.Equal(t, map[string]any{"firstName": long}, attempt.Payload["traits"])
}
