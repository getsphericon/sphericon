package collect_test

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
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
// fills only what the Contact has none of. An Identify through the public collect key is a claim
// (ADR 0171): on a Contact that exists it fills what is empty and never replaces or clears.
func TestIdentifyWritesCoreAttributesFromTraitsAndFillsFromTheBrowser(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.CollectAcme(t)
	ctx := t.Context()

	_, err := c.CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorID: "v-core",
		Email:     collectapi.NewOptNilEmailAddress("core.traits@example.com"),
		Traits: collectapi.NewOptNilJSONObject(collectapi.JSONObject{
			fieldname.FirstName: jx.Raw(`"Ada"`),
			fieldname.Country:   jx.Raw(`"gb"`),
			fieldname.TimeZone:  jx.Raw(`"Mars/Olympus"`),
		}),
		Context: collectapi.NewOptNilCollectIdentifyContext(collectapi.CollectIdentifyContext{
			TimeZone: collectapi.NewOptNilBrowserTimeZone(collectapi.BrowserTimeZone("Europe/London")),
			Locale:   collectapi.NewOptNilBrowserLocale(collectapi.BrowserLocale("en-GB")),
		}),
	})
	require.NoError(t, err)

	ct, err := env.Unscoped.Contact.Query().Where(contact.Email("core.traits@example.com")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, "Ada", lo.FromPtr(ct.FirstName))
	assert.Equal(t, "GB", lo.FromPtr(ct.Country))
	assert.Equal(t, "Europe/London", lo.FromPtr(ct.TimeZone), "an invalid trait is dropped, so the browser's zone fills")
	assert.Equal(t, "en-GB", lo.FromPtr(ct.Locale))
	assert.Empty(t, ct.CustomFields, "no trait became a Custom field")

	exists, err := env.Unscoped.CustomField.Query().
		Where(customfield.WorkspaceID(fixtures.AcmeID), customfield.KeyIn("firstName", "country", "timeZone")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, exists)

	_, err = c.CollectIdentifyCreate(ctx, &collectapi.CollectIdentifyInput{
		VisitorID: "v-core",
		Email:     collectapi.NewOptNilEmailAddress("core.traits@example.com"),
		Traits:    collectapi.NewOptNilJSONObject(collectapi.JSONObject{"firstName": jx.Raw(`"Augusta"`), "country": jx.Raw(`null`)}),
		Context: collectapi.NewOptNilCollectIdentifyContext(collectapi.CollectIdentifyContext{
			TimeZone: collectapi.NewOptNilBrowserTimeZone(collectapi.BrowserTimeZone("Asia/Tokyo")),
		}),
	})
	require.NoError(t, err)

	again, err := env.Unscoped.Contact.Get(ctx, ct.ID)
	require.NoError(t, err)
	assert.Equal(t, "Ada", lo.FromPtr(again.FirstName), "a claim never replaces")
	assert.Equal(t, "GB", lo.FromPtr(again.Country), "a claim never clears")
	assert.Equal(t, "Europe/London", lo.FromPtr(again.TimeZone), "the browser never replaces a stored zone")
}
