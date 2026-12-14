package sources_test

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/internal/dnstest"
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

	deliverSegmentOK(t, env, "identify_new_user")
	c := starkContact(t, env, "user-ada")
	assert.Equal(t, contact.SourceEventSource, c.Source)
	assert.Equal(t, "ada.lovelace@example.com", c.Email.String())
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

	deliverSegmentOK(t, env, "identify_existing_user")
	c := starkContact(t, env, "user-1")
	assert.Equal(t, "Berlin", *c.City, "an empty attribute is filled")
	assert.Equal(t, "Clear", *c.FirstName, "a set attribute is left")
	assert.Equal(t, fixtures.ContactStarkFullEmail, c.Email.String())
	assert.Equal(t, fixtures.ContactStarkFullPhone, *c.Phone)
	assert.Equal(t, contact.SourceManual, c.Source)
}

func TestAnIdentifyWithAnAddressWithoutMailCreatesTheContactWithoutIt(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))

	deliverSegmentOK(t, env, "identify_no_mail_domain")
	c := starkContact(t, env, "user-grace")
	assert.Nil(t, c.Email)
	assert.Equal(t, "Grace", *c.FirstName)
}

func TestAnIdentifyWithAnAddressAlreadyHeldPassesTheMailCheck(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))

	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: `{"type":"identify","userId":"user-held","traits":{"email":"` + fixtures.ContactStarkFullEmail + `"}}`})
	c, err := env.DB.Scoped(fixtures.StarkID).Contact().Get(t.Context(), fixtures.ContactStarkFullID)
	require.NoError(t, err)
	assert.Equal(t, "user-1", *c.SubjectID, "the Contact that holds the address is the one named, and it keeps its Subject ID")
}

func TestAnIdentifyThatNamesNoAliasKeyAnswers400WithItsReasonAndCreatesNothing(t *testing.T) {
	env := setup(t)
	before := starkContactIDs(t, env)

	rec := deliverSegment(t, env, "identify_no_alias_key")

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	detail := problemOf(t, rec)
	after := starkContactIDs(t, env)
	outcomes := attemptOutcomes(t, env, "segment")
	assert.Contains(t, detail, "an identify needs a userId, an email or a phone")
	assert.Equal(t, before, after)
	assert.Equal(t, []string{"rejected"}, outcomes)
}

func TestAnIdentifyThroughAnEventSourceIsRecordedAsTheIdentifyCallWithNoAction(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))
	deliver(t, env, delivery{path: rudderPath, key: rudderKey, body: recorded(t, "segment", "identify_new_user")})

	rows, err := env.DB.Scoped(fixtures.StarkID).TrackingAttempt().Query().All(t.Context())
	require.NoError(t, err)

	ada := starkContact(t, env, "user-ada")
	attempts := lo.Map(rows, func(r *ent.TrackingAttempt, _ int) string {
		return string(r.Call) + "|" + r.Action + "|" + r.Outcome + " " + r.SubjectID + " " + strconv.FormatInt(lo.FromPtr(r.ContactID), 10)
	})
	assert.Equal(t, []string{"identify||accepted user-ada " + strconv.FormatInt(ada.ID, 10)}, attempts)
}

// Stark's Segment Event source is not declared server-only and its RudderStack one is (fixtures).
func TestAnIdentifyThroughAServerOnlyEventSourceOverwritesCoreAttributesAndThroughOneNotDeclaredLeavesThem(t *testing.T) {
	for name, tc := range map[string]struct {
		path, key string
		firstName string
		city      *string
	}{
		"not declared": {segmentPath, segmentKey, "Clear", new("Berlin")},
		"declared":     {rudderPath, rudderKey, "Overwritten", new("Berlin")},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			deliverOK(t, env, delivery{path: tc.path, key: tc.key, body: recorded(t, "segment", "identify_existing_user")})
			c := starkContact(t, env, "user-1")
			assert.Equal(t, tc.firstName, *c.FirstName)
			assert.Equal(t, tc.city, c.City)
			assert.Equal(t, fixtures.ContactStarkFullEmail, c.Email.String(), "a set alias key is never replaced")
		})
	}
}

func TestAnIdentifyThroughAServerOnlyEventSourceFillsAnEmptyAliasKeyOfAnExistingContact(t *testing.T) {
	body := `{"type":"identify","userId":"user-aliased","traits":{"email":"` + fixtures.ContactStarkAliasedEmail + `"}}`
	for name, tc := range map[string]struct {
		path, key string
		subjectID *string
	}{
		"not declared": {segmentPath, segmentKey, nil},
		"declared":     {rudderPath, rudderKey, new("user-aliased")},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)

			deliverOK(t, env, delivery{path: tc.path, key: tc.key, body: body})
			c, err := env.DB.Scoped(fixtures.StarkID).Contact().Get(t.Context(), fixtures.ContactStarkAliasedID)
			require.NoError(t, err)
			assert.Equal(t, tc.subjectID, c.SubjectID, "a claim fills no alias key; a proven identify does")
		})
	}
}

func TestARudderStackIdentifyWithTraitsOnlyInContextTraitsCreatesItsContactAsASegmentOneDoes(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: recorded(t, "rudderstack", "identify_context_traits")})
	c := starkContact(t, env, "user-rudder-ada")
	assert.Equal(t, "ada.lovelace@example.com", c.Email.String())
	assert.Equal(t, "+14155550142", *c.Phone)
	assert.Equal(t, "Ada", *c.FirstName)
	assert.Equal(t, "Lovelace", *c.LastName)
	assert.Equal(t, "GB", *c.Country)
	assert.Equal(t, "Europe/London", *c.TimeZone)
	assert.Equal(t, map[string]any{"plan": "pro"}, c.CustomFields)
}

func TestAnIdentifyWithANonEmptyTraitsTakesItWholeAndNoKeyOfContextTraitsReachesTheContact(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))
	body := `{"type":"identify","userId":"user-whole","traits":{"firstName":"Top"},` +
		`"context":{"traits":{"email":"stale@example.com","phone":"+14155550199","lastName":"Stale","plan":"pro"}}}`

	for _, d := range []delivery{{path: segmentPath, key: segmentKey}, {path: rudderPath, key: rudderKey}} {
		d.body = strings.Replace(body, "user-whole", "user-whole-"+d.path[9:10], 1)
		deliverOK(t, env, d)
		c := starkContact(t, env, "user-whole-"+d.path[9:10])
		assert.Equal(t, "Top", *c.FirstName)
		assert.Nil(t, c.Email)
		assert.Nil(t, c.Phone)
		assert.Nil(t, c.LastName)
		assert.Empty(t, c.CustomFields)
	}
}

func TestAnIdentifyWithAnEmptyTraitsObjectTakesContextTraits(t *testing.T) {
	env := setup(t, mailAt(t, "example.com"))
	body := `{"type":"identify","userId":"user-empty","traits":{},"context":{"traits":{"email":"empty@example.com","firstName":"Eve"}}}`

	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: body})
	c := starkContact(t, env, "user-empty")
	assert.Equal(t, "empty@example.com", c.Email.String())
	assert.Equal(t, "Eve", *c.FirstName)
}

// Stark's Segment Event source is not declared server-only and its RudderStack one is (fixtures).
func TestAnIdentifyDeclaresACustomFieldByUseOnlyThroughAServerOnlyEventSource(t *testing.T) {
	for name, tc := range map[string]struct {
		path, key string
		declared  bool
		stored    map[string]any
	}{
		"not declared": {segmentPath, segmentKey, false, map[string]any{"plan": "pro"}},
		"declared":     {rudderPath, rudderKey, true, map[string]any{"plan": "pro", "lifetime_value": float64(42)}},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)
			body := `{"type":"identify","userId":"user-declares","traits":{"lifetime_value":42,"plan":"pro"}}`

			deliverOK(t, env, delivery{path: tc.path, key: tc.key, body: body})
			defined, err := env.Unscoped.CustomField.Query().Where(customfield.WorkspaceID(fixtures.StarkID), customfield.Key("lifetime_value")).Exist(t.Context())
			require.NoError(t, err)
			assert.Equal(t, tc.declared, defined)
			c := starkContact(t, env, "user-declares")
			assert.Equal(t, tc.stored, c.CustomFields)
		})
	}
}
