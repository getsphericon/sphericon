package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An update made on a revision the Template has moved past is a 409 revision_changed, and the row
// stays as the write before it left it (ADR 0119).
func TestSiteTemplateUpdateOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.TemplateWelcomeID)}
	read, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceId: fixtures.AcmeID, ID: params.ID})
	require.NoError(t, err)

	first, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Revision: siteapi.NewOptRevision(read.Revision), Subject: siteapi.NewOptString("First")}, params)
	require.NoError(t, err)
	_, err = c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Revision: siteapi.NewOptRevision(read.Revision), Subject: siteapi.NewOptString("Second")}, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeRevisionChanged, refused.Code.Value)
	assert.Equal(t, read.Revision+1, first.Revision)
	stored := env.DB.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	assert.Equal(t, "First", stored.Subject)
	assert.EqualValues(t, first.Revision, stored.Revision)
}

// An update that names no revision writes over whatever revision the Template is at, and the last
// write wins (ADR 0205): one made after a write the console never read goes through.
func TestSiteTemplateUpdateWithoutARevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.TemplateWelcomeID)}
	before := env.DB.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	first, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{
		Revision: siteapi.NewOptRevision(siteapi.Revision(before.Revision)), Subject: siteapi.NewOptString("First"),
	}, params)
	require.NoError(t, err)

	second, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Subject: siteapi.NewOptString("Second")}, params)

	require.NoError(t, err)
	stored := env.DB.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	assert.Equal(t, "Second", stored.Subject)
	assert.Equal(t, first.Revision+1, second.Revision)
	assert.EqualValues(t, second.Revision, stored.Revision)
}
