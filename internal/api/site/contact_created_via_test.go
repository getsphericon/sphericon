package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

func TestAContactCreatedByHandInTheSiteIsCreatedViaManual(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString("via-hand@example.com")}, siteapi.SiteContactsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	created, err := env.Unscoped.Contact.Query().Where(contact.Email("via-hand@example.com")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, createdvia.Manual, created.CreatedVia)
}

// A Condition tests how a Contact was created on the property createdVia of contact.created.
func TestASiteConditionTestsWhatAContactWasCreatedVia(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	_, err := c.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString("via-condition@example.com")}, siteapi.SiteContactsCreateParams{WorkspaceID: acme})
	require.NoError(t, err)

	count := func(via string) int32 {
		def := `{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"via-condition@example.com"}},` +
			`{"kind":"event","selection":{"kind":"system","action":"contact.created","channels":[]},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[` +
			`{"kind":"property","key":"createdVia","test":{"kind":"text","operator":"eq","value":"` + via + `"}}]}}]}`
		res, err := c.SiteSegmentsPreview(ctx, &siteapi.SitePreviewSegmentInput{
			Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, def)),
		}, siteapi.SiteSegmentsPreviewParams{WorkspaceID: acme})
		require.NoError(t, err)
		return res.Count
	}

	assert.Equal(t, int32(1), count("manual"))
	assert.Equal(t, int32(0), count("api"))
}
