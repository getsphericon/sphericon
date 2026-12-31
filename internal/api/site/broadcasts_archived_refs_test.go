package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An archived Segment or Integration leaves new work: a Broadcast cannot be created with one.
func TestSiteBroadcastsCreateRefusesAnArchivedSegmentOrIntegration(t *testing.T) {
	for name, change := range map[string]func(form *siteapi.SiteCreateEmailBroadcastInput){
		"segment": func(form *siteapi.SiteCreateEmailBroadcastInput) {
			form.SegmentID = siteapi.NewOptEntityID(eid(fixtures.SegmentArchivedID))
		},
		"integration": func(form *siteapi.SiteCreateEmailBroadcastInput) {
			form.IntegrationID = siteapi.NewOptNilEntityID(eid(fixtures.IntegrationAcmeArchivedID))
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewBroadcastForm(gofakeit.New(1))
			form.Name = "retired"
			change(form)

			_, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Empty(t, env.Unscoped.Broadcast.Query().Where(broadcast.Name("retired")).IDsX(t.Context()))
		})
	}
}

// Nor can an update change to one.
func TestSiteBroadcastsUpdateRefusesAnArchivedSegmentOrIntegration(t *testing.T) {
	for name, change := range map[string]func(form *siteapi.SiteUpdateEmailBroadcastInput){
		"segment": func(form *siteapi.SiteUpdateEmailBroadcastInput) {
			form.SegmentID = siteapi.NewNilEntityID(eid(fixtures.SegmentArchivedID))
		},
		"integration": func(form *siteapi.SiteUpdateEmailBroadcastInput) {
			form.IntegrationID = siteapi.NewNilEntityID(eid(fixtures.IntegrationAcmeArchivedID))
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
			form := fakeBroadcastForm(gofakeit.New(1))
			change(form)

			_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, fixtures.BroadcastDraftName, env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID).Name)
		})
	}
}

// The stored Segment, archived since it was chosen, is not checked again, so the draft stays editable.
func TestSiteBroadcastsUpdateKeepsASegmentArchivedSince(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the Segment archived after the draft chose it is the input of the update under test
	_, err := testhelper.Module[*segments.Module](env).Archive(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.SegmentProPlanID)
	require.NoError(t, err)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastProSegmentID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.SegmentID = siteapi.NewNilEntityID(eid(fixtures.SegmentProPlanID))

	updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, updated.Name)
	assert.Equal(t, form.SegmentID, updated.SegmentID)
}
