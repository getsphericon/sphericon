package collect_test

import (
	"strings"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Live Events names each trait of a core attribute the tracker's Identify sent that was left out
// (ADR 0072).
func TestCollectIdentifySaysInLiveEventsWhichTraitsItLeftOut(t *testing.T) {
	long := strings.Repeat("é", 300)
	for name, tc := range map[string]struct {
		phone  collectapi.OptNilIdentifyPhone
		traits collectapi.JSONObject
		locale *string
		reason string
	}{
		"a locale": {
			traits: collectapi.JSONObject{"locale": jx.Raw(`"kz"`)},
			reason: `Stored, with a warning: locale left out: got "kz", expected a BCP 47 language tag`,
		},
		"a country and a time zone": {
			traits: collectapi.JSONObject{"country": jx.Raw(`"Kazakhstan"`), "timeZone": jx.Raw(`"Mars/Olympus"`)},
			reason: `Stored, with a warning: country left out: got "Kazakhstan", expected an ISO 3166-1 alpha-2 country code; ` +
				`timeZone left out: got "Mars/Olympus", expected an IANA time zone name`,
		},
		"a number, beside a null": {
			traits: collectapi.JSONObject{"birthday": jx.Raw(`19900101`), "city": jx.Raw(`null`)},
			reason: `Stored, with a warning: birthday left out: got 19900101, expected a date written as YYYY-MM-DD`,
		},
		"a long value": {
			traits: collectapi.JSONObject{"firstName": jx.Raw(testhelper.JSONString(long))},
			reason: `Stored, with a warning: firstName left out: got "` + strings.Repeat("é", 99) + `…, expected a text of at most 255 characters`,
		},
		"a phone that is none beside a locale": {
			phone:  collectapi.NewOptNilIdentifyPhone("call me"),
			traits: collectapi.JSONObject{"locale": jx.Raw(`"kz"`)},
			reason: `Stored, with a warning: the phone was left out, since it is no phone number or lacks its country code; ` +
				`locale left out: got "kz", expected a BCP 47 language tag`,
		},
		"valid traits": {
			traits: collectapi.JSONObject{"locale": jx.Raw(`"kk"`), "country": jx.Raw(`"KZ"`)},
			locale: new("kk"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
				VisitorID: "dev-traits",
				Email:     collectapi.NewOptNilEmailAddress("traits@example.com"),
				Phone:     tc.phone,
				Traits:    collectapi.NewOptNilJSONObject(tc.traits),
			})

			require.NoError(t, err)
			created := scoped.New(env.DB, fixtures.AcmeID).Contact().Query().Where(contact.Email("traits@example.com")).OnlyX(t.Context())
			assert.Equal(t, tc.locale, created.Locale)
			attempt := scoped.New(env.DB, fixtures.AcmeID).TrackingAttempt().Query().Where(trackingattempt.VisitorID("dev-traits")).OnlyX(t.Context())
			assert.Equal(t, "accepted", attempt.Outcome)
			assert.Equal(t, tc.reason, attempt.Reason)
		})
	}
}
