package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A blank Broadcast name, empty or whitespace only, is the client's to fix: 400 with the same
// message the external API gives. The rule itself is tested at the broadcasts module.
func TestSiteBroadcastsRefuseABlankNameWith400(t *testing.T) {
	for _, name := range []string{"", "   "} {
		t.Run("create "+name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.SiteActor(t, fixtures.OwnerJohnEmail)

			_, err := c.SiteEmailBroadcastsCreate(t.Context(), &siteapi.SiteCreateEmailBroadcastInput{Name: siteapi.Name(name), Variants: testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{}), SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID))},
				siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, "name must not be empty", testhelper.SiteMessage(refused))
		})
		t.Run("update "+name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.SiteActor(t, fixtures.OwnerJohnEmail)
			ctx := t.Context()

			_, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
				in.Name = siteapi.Name(name)
			}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastDraftID)})
			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, "name must not be empty", testhelper.SiteMessage(refused))
			assert.Equal(t, fixtures.BroadcastDraftName, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).Name)
		})
	}
}
