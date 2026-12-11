package sources_test

import (
	"net"
	"net/http"
	"strconv"
	"testing"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// mailAt is a resolver in which only the domains named have mail; every other domain is unreachable
// by mail (ADR 0117).
func mailAt(t *testing.T, domains ...string) testhelper.Option {
	t.Helper()
	zones := map[string]mockdns.Zone{}
	for _, d := range domains {
		zones[d+"."] = mockdns.Zone{MX: []net.MX{{Host: "mail." + d + ".", Pref: 10}}}
	}
	return testhelper.WithMailResolver(dnstest.Resolver(t, zones))
}

// defineStarkField is a Custom field Stark defines, so that a trait of its key becomes a value.
func defineStarkField(t *testing.T, env *testhelper.TestEnv, key string, typ customfield.Type) {
	t.Helper()
	env.Feed(t, func(tx *ent.Client) error {
		return tx.CustomField.Create().SetWorkspaceID(fixtures.StarkID).SetKey(key).SetName(key).SetType(typ).Exec(t.Context())
	})
}

// starkContactIDs are the ids of Stark's Contacts, in order.
func starkContactIDs(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	ids, err := env.DB.Scoped(fixtures.StarkID).Contact().Query().Order(ent.Asc(contact.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

func starkContact(t *testing.T, env *testhelper.TestEnv, subjectID string) *ent.Contact {
	t.Helper()
	c, err := env.DB.Scoped(fixtures.StarkID).Contact().Query().Where(contact.SubjectID(subjectID)).Only(t.Context())
	require.NoError(t, err)
	return c
}

func TestAnIdentifyOfAnUnknownPersonCreatesItsContactAsAnEventSourceClaim(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))
	defineStarkField(t, env, "plan", customfield.TypeString)

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_new_user")})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	c := starkContact(t, env, "user-ada")
	assert.Equal(t, contact.SourceEventSource, c.Source)
	assert.Equal(t, "ada.lovelace@example.com", *c.Email)
	assert.Equal(t, "+14155550142", *c.Phone)
	assert.Equal(t, "Ada", *c.FirstName)
	assert.Equal(t, "Lovelace", *c.LastName)
	assert.Equal(t, "GB", *c.Country)
	assert.Equal(t, "Europe/London", *c.TimeZone)
	assert.Equal(t, map[string]any{"plan": "pro"}, c.CustomFields, "a trait of a defined Custom field is its value; the others are dropped")
	outcomes := attemptOutcomes(t, env, "segment")
	assert.Equal(t, []string{"accepted"}, outcomes)
}

func TestAnIdentifyOfAKnownContactFillsOnlyWhatIsEmptyAndMovesNoAliasKey(t *testing.T) {
	env := setup(t)

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_existing_user")})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	c := starkContact(t, env, "user-1")
	assert.Equal(t, "Berlin", *c.City, "an empty attribute is filled")
	assert.Equal(t, "Clear", *c.FirstName, "a set attribute is left")
	assert.Equal(t, fixtures.ContactStarkFullEmail, *c.Email)
	assert.Equal(t, fixtures.ContactStarkFullPhone, *c.Phone)
	assert.Equal(t, contact.SourceManual, c.Source)
}

func TestAnIdentifyWithAnAddressWithoutMailCreatesTheContactWithoutIt(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_no_mail_domain")})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	c := starkContact(t, env, "user-grace")
	assert.Nil(t, c.Email)
	assert.Equal(t, "Grace", *c.FirstName)
}

func TestAnIdentifyWithAnAddressAlreadyHeldPassesTheMailCheck(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: `{"type":"identify","userId":"user-held","traits":{"email":"` + fixtures.ContactStarkFullEmail + `"}}`})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	c, err := env.DB.Scoped(fixtures.StarkID).Contact().Get(t.Context(), fixtures.ContactStarkFullID)
	require.NoError(t, err)
	assert.Equal(t, "user-1", *c.SubjectID, "the Contact that holds the address is the one named, and it keeps its Subject ID")
}

func TestAnIdentifyThatNamesNoAliasKeyAnswers400WithItsReasonAndCreatesNothing(t *testing.T) {
	env := setup(t)
	before := starkContactIDs(t, env)

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_no_alias_key")})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	detail := problemOf(t, rec)
	after := starkContactIDs(t, env)
	outcomes := attemptOutcomes(t, env, "segment")
	assert.Contains(t, detail, "an identify needs a userId, an email or a phone")
	assert.Equal(t, before, after)
	assert.Equal(t, []string{"rejected"}, outcomes)
}

func TestLiveEventsShowsAnIdentifyThroughAnEventSourceAsAnIdentifyAttempt(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))
	deliver(t, env, delivery{path: rudderPath, key: rudderKey, body: recorded(t, "segment", "identify_new_user")})

	rows, err := env.DB.Scoped(fixtures.StarkID).TrackingAttempt().Query().All(t.Context())
	require.NoError(t, err)

	ada := starkContact(t, env, "user-ada")
	attempts := lo.Map(rows, func(r *ent.TrackingAttempt, _ int) string {
		return r.Action + " " + r.Outcome + " " + r.SubjectID + " " + strconv.FormatInt(lo.FromPtr(r.ContactID), 10)
	})
	assert.Equal(t, []string{"Identify accepted user-ada " + strconv.FormatInt(ada.ID, 10)}, attempts)
}

// declareServerOnly declares Stark's Segment Event source server-only (or not), as an Owner does.
func declareServerOnly(t *testing.T, env *testhelper.TestEnv, serverOnly bool) {
	t.Helper()
	_, err := testhelper.Module[*eventsources.Module](env).Declare(t.Context(), env.DB.Scoped(fixtures.StarkID), fixtures.EventSourceStarkSegmentID, serverOnly)
	require.NoError(t, err)
}

func TestAnIdentifyThroughAServerOnlyEventSourceOverwritesCoreAttributesAndThroughOneNotDeclaredLeavesThem(t *testing.T) {
	for name, tc := range map[string]struct {
		serverOnly bool
		firstName  string
		city       *string
	}{
		"not declared": {false, "Clear", lo.ToPtr("Berlin")},
		"declared":     {true, "Overwritten", lo.ToPtr("Berlin")},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)
			declareServerOnly(t, env, tc.serverOnly)

			rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: recorded(t, "segment", "identify_existing_user")})

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			c := starkContact(t, env, "user-1")
			assert.Equal(t, tc.firstName, *c.FirstName)
			assert.Equal(t, tc.city, c.City)
			assert.Equal(t, fixtures.ContactStarkFullEmail, *c.Email, "a set alias key is never replaced")
		})
	}
}

func TestAnIdentifyThroughAServerOnlyEventSourceFillsAnEmptyAliasKeyOfAnExistingContact(t *testing.T) {
	body := `{"type":"identify","userId":"user-aliased","traits":{"email":"` + fixtures.ContactStarkAliasedEmail + `"}}`
	for name, tc := range map[string]struct {
		serverOnly bool
		subjectID  *string
	}{
		"not declared": {false, nil},
		"declared":     {true, lo.ToPtr("user-aliased")},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)
			declareServerOnly(t, env, tc.serverOnly)

			rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: body})

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			c, err := env.DB.Scoped(fixtures.StarkID).Contact().Get(t.Context(), fixtures.ContactStarkAliasedID)
			require.NoError(t, err)
			assert.Equal(t, tc.subjectID, c.SubjectID, "a claim fills no alias key; a proven identify does")
		})
	}
}
