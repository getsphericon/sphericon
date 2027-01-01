package site_test

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An update is not compared with the revision the Template has: the last write wins (ADR 0205), made on a
// revision the Template has moved past or on none.
func TestSiteTemplatesUpdateWritesOverANewerRevision(t *testing.T) {
	for name, revision := range map[string]jx.Raw{
		"read before the last write": asRead(1),
		"never read":                 nil,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
			params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.QuillID), TemplateID: eid(fixtures.TemplateQuillCoauthoredID)}
			form := &siteapi.SiteUpdateTemplateInput{Revision: revision, Subject: siteapi.NewOptString("The last one")}

			updated, err := quinn.SiteTemplatesUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, "The last one", updated.Subject)
			assert.Equal(t, siteapi.Revision(4), updated.Revision)
			stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateQuillCoauthoredID)
			assert.Equal(t, "The last one", stored.Subject)
			assert.Equal(t, int64(4), stored.Revision)
		})
	}
}
