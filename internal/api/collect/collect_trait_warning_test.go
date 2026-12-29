package collect_test

import (
	"strings"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/trackingattempt"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Live Events names each trait of a core attribute the tracker's Identify sent that was left out
// (ADR 0072).
func TestCollectIdentifySaysInLiveEventsWhichTraitsItLeftOut(t *testing.T) {
	long := strings.Repeat("я", 300)
	for name, tc := range map[string]struct {
		traits collectapi.JSONObject
		reason string
	}{
		"a locale": {
			collectapi.JSONObject{"locale": jx.Raw(`"kz"`)},
			`Stored, with a warning: locale left out: got "kz", expected a BCP 47 language tag`,
		},
		"a country and a time zone": {
			collectapi.JSONObject{"country": jx.Raw(`"Kazakhstan"`), "timeZone": jx.Raw(`"Mars/Olympus"`)},
			`Stored, with a warning: country left out: got "Kazakhstan", expected an ISO 3166-1 alpha-2 country code; ` +
				`timeZone left out: got "Mars/Olympus", expected an IANA time zone name`,
		},
		"a number, beside a null": {
			collectapi.JSONObject{"birthday": jx.Raw(`19900101`), "city": jx.Raw(`null`)},
			`Stored, with a warning: birthday left out: got 19900101, expected a date written as YYYY-MM-DD`,
		},
		"a long value": {
			collectapi.JSONObject{"firstName": jx.Raw(`"` + long + `"`)},
			`Stored, with a warning: firstName left out: got "` + strings.Repeat("я", 99) + `…, expected a text of at most 255 characters`,
		},
		"valid traits": {
			collectapi.JSONObject{"locale": jx.Raw(`"kk"`), "country": jx.Raw(`"KZ"`)},
			"",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
				VisitorID: "dev-traits",
				Email:     collectapi.NewOptNilEmailAddress("traits@example.com"),
				Traits:    collectapi.NewOptNilJSONObject(tc.traits),
			})

			require.NoError(t, err)
			attempt := env.DB.Scoped(fixtures.AcmeID).TrackingAttempt().Query().Where(trackingattempt.VisitorID("dev-traits")).OnlyX(t.Context())
			assert.Equal(t, "accepted", attempt.Outcome)
			assert.Equal(t, tc.reason, attempt.Reason)
		})
	}
}
