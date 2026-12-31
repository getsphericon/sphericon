package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An update made on a revision the Template has moved past is not compared with it, so it is written
// over the write before it (ADR 0205).
func TestSiteTemplateUpdateOnAnOldRevisionIsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TemplateID: idStr(fixtures.TemplateWelcomeID)}
	read, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TemplateID: params.TemplateID})
	require.NoError(t, err)

	first, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Revision: asRead(read.Revision), Subject: siteapi.NewOptString("First")}, params)
	require.NoError(t, err)
	second, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Revision: asRead(read.Revision), Subject: siteapi.NewOptString("Second")}, params)

	require.NoError(t, err)
	assert.Equal(t, read.Revision+1, first.Revision)
	stored := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	assert.Equal(t, "Second", stored.Subject)
	assert.EqualValues(t, second.Revision, stored.Revision)
}

// An update that names no revision writes over whatever revision the Template is at, and the last
// write wins (ADR 0205): one made after a write the frontend never read goes through.
func TestSiteTemplateUpdateWithoutARevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TemplateID: idStr(fixtures.TemplateWelcomeID)}
	first, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Subject: siteapi.NewOptString("First")}, params)
	require.NoError(t, err)

	second, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Subject: siteapi.NewOptString("Second")}, params)

	require.NoError(t, err)
	stored := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	assert.Equal(t, "Second", stored.Subject)
	assert.Equal(t, first.Revision+1, second.Revision)
	assert.EqualValues(t, second.Revision, stored.Revision)
}
