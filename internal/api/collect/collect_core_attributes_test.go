package collect_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/customfield"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// ADR 0072: a trait named after a core attribute writes the attribute, and the browser's context
// fills only what the Contact has none of.
func TestIdentifyWritesCoreAttributesFromTraitsAndFillsFromTheBrowser(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.Email = collectapi.NewOptNilEmailAddress("core.traits@example.com")
	form.Traits = collectapi.NewOptNilJSONObject(collectapi.JSONObject{
		fieldname.FirstName: jx.Raw(`"Ada"`),
		fieldname.Country:   jx.Raw(`"gb"`),
		fieldname.TimeZone:  jx.Raw(`"Mars/Olympus"`),
	})
	form.Context = collectapi.NewOptNilCollectIdentifyContext(collectapi.CollectIdentifyContext{
		TimeZone: collectapi.NewOptNilBrowserTimeZone("Europe/London"),
		Locale:   collectapi.NewOptNilBrowserLocale("en-GB"),
	})

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	created, err := env.Unscoped.Contact.Query().Where(contact.Email("core.traits@example.com")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, new("Ada"), created.FirstName)
	assert.Equal(t, new("GB"), created.Country)
	assert.Equal(t, new("Europe/London"), created.TimeZone, "an invalid trait is dropped, so the browser's zone fills")
	assert.Equal(t, new("en-GB"), created.Locale)
	assert.Empty(t, created.CustomFields, "no trait became a Custom field")
	exists, err := env.Unscoped.CustomField.Query().
		Where(customfield.WorkspaceID(fixtures.AcmeID), customfield.KeyIn("firstName", "country", "timeZone")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists)
}

// An Identify through the public collect key is a claim (ADR 0171): on a Contact that exists it fills
// what is empty and never replaces or clears. Liam has a name, a country and a time zone.
func TestAClaimedIdentifyReplacesAndClearsNoCoreAttribute(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.Email = collectapi.NewOptNilEmailAddress(fixtures.ContactLiamEmail)
	form.Traits = collectapi.NewOptNilJSONObject(collectapi.JSONObject{"firstName": jx.Raw(`"Augusta"`), "country": jx.Raw(`null`)})
	form.Context = collectapi.NewOptNilCollectIdentifyContext(collectapi.CollectIdentifyContext{
		TimeZone: collectapi.NewOptNilBrowserTimeZone("Asia/Tokyo"),
	})

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	liam := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactLiamID)
	assert.Equal(t, new("Liam"), liam.FirstName, "a claim never replaces")
	assert.Equal(t, new("US"), liam.Country, "a claim never clears")
	assert.Equal(t, new("America/New_York"), liam.TimeZone, "the browser never replaces a stored zone")
}
