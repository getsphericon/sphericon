package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	siteapi "github.com/getsphericon/sphericon/gen/site"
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
			stored := env.Unscoped.Broadcast.Query().Where(broadcast.Name("retired")).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

// Nor can an update change to one.
func TestSiteBroadcastsUpdateRefusesAnArchivedSegmentOrIntegration(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(form *siteapi.SiteUpdateEmailBroadcastInput)
		field  string
	}{
		"segment": {func(form *siteapi.SiteUpdateEmailBroadcastInput) {
			form.SegmentID = siteapi.NewNilEntityID(eid(fixtures.SegmentArchivedID))
		}, "segmentId"},
		"integration": {func(form *siteapi.SiteUpdateEmailBroadcastInput) {
			form.IntegrationID = siteapi.NewNilEntityID(eid(fixtures.IntegrationAcmeArchivedID))
		}, "integrationId"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
			form := fakeBroadcastForm(gofakeit.New(1))
			tc.change(form)

			_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refused.Fields, tc.field)
			stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID)
			assert.Equal(t, fixtures.BroadcastDraftName, stored.Name)
			assert.Equal(t, new(int64(fixtures.SegmentAllContactsAcmeID)), stored.SegmentID)
			assert.Nil(t, stored.IntegrationID)
		})
	}
}

// The stored Segment, archived since it was chosen, is not checked again, so the draft stays editable.
func TestSiteBroadcastsUpdateKeepsASegmentArchivedSince(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.StagedOwnerEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.StagedID), BroadcastID: eid(fixtures.BroadcastStagedDraftArchivedSegmentID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.SegmentID = siteapi.NewNilEntityID(eid(fixtures.SegmentStagedArchivedID))
	form.IntegrationID = siteapi.NewNilEntityID(eid(fixtures.IntegrationStagedEmailID))

	updated, err := owner.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, updated.Name)
	assert.Equal(t, form.SegmentID, updated.SegmentID)
}
