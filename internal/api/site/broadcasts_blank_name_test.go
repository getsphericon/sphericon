package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A blank Broadcast name, empty or whitespace only, is the client's to fix: 400 with the same
// message the external API gives. The rule itself is tested at the broadcasts module.
func TestSiteBroadcastsCreateRefusesABlankName(t *testing.T) {
	for name, blank := range map[string]siteapi.Name{"empty": "", "whitespace": "   "} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewBroadcastForm(gofakeit.New(1))
			form.Name = blank

			_, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, "name must not be empty", testhelper.SiteMessage(refusal))
		})
	}
}

func TestSiteBroadcastsUpdateRefusesABlankName(t *testing.T) {
	for name, blank := range map[string]siteapi.Name{"empty": "", "whitespace": "   "} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
			form := fakeBroadcastForm(gofakeit.New(1))
			form.Name = blank

			_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, "name must not be empty", testhelper.SiteMessage(refusal))
			stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID)
			assert.Equal(t, fixtures.BroadcastDraftName, stored.Name)
		})
	}
}
