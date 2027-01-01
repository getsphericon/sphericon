package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Broadcast starts life as a draft nobody has received.
func TestSiteBroadcastsCreate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewBroadcastForm(gofakeit.New(1))

	created, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, created.Name)
	assert.Equal(t, form.Variants[0].Subject.Value, created.Variants[0].Subject)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, created.SendState)
	assert.Equal(t, int32(0), created.Stats.RecipientsTotal)
}

func TestSiteBroadcastsUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := fakeBroadcastForm(gofakeit.New(1))

	updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, updated.Name)
	assert.Equal(t, form.SegmentID, updated.SegmentID)
	assert.Equal(t, form.IntegrationID, updated.IntegrationID)
	assert.Equal(t, form.FromEmail, updated.FromEmail)
	assert.Equal(t, form.Variants[0].Subject, updated.Variants[0].Subject)
	assert.Equal(t, form.Variants[0].FromName, updated.Variants[0].FromName)
}

// An update writes the Broadcast whole (ADR 0203): an empty sender name or email is the Integration's
// default, and a null integration is the Channel's default.
func TestSiteBroadcastsUpdateClearsTheSender(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.FromEmail = ""
	form.Variants[0].FromName = ""
	form.IntegrationID = siteapi.NilEntityID{Null: true}

	updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Empty(t, updated.FromEmail)
	assert.Empty(t, updated.Variants[0].FromName)
	assert.True(t, updated.IntegrationID.Null)
}

func TestSiteBroadcastsSchedule(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(24 * time.Hour))}

	scheduled, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
	assert.False(t, scheduled.Schedule.Null)
}

// A draft and a scheduled Broadcast are sent at once.
func TestSiteBroadcastsSend(t *testing.T) {
	for name, id := range map[string]int64{"draft": fixtures.BroadcastDraftID, "scheduled": fixtures.BroadcastScheduledID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)}
			form := &siteapi.RevisionInput{Revision: 1}

			sent, err := john.SiteBroadcastsSend(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.BroadcastSendStateSending, sent.SendState)
			assert.True(t, sent.Schedule.Null)
			stored := env.Unscoped.Broadcast.GetX(t.Context(), id)
			assert.Nil(t, stored.ScheduledAt)
			assert.NotNil(t, stored.SendingStartedAt)
			queued := env.JobsOf(t, broadcasts.SendArgs{}.Kind())
			require.Equal(t, []any{float64(id)}, lo.Map(queued, func(args map[string]any, _ int) any { return args["broadcast_id"] }))
			assert.NotContains(t, queued[0], "scheduled_at", "an immediate send names no time")
		})
	}
}

// A reference to another Workspace's Segment or Integration is refused, and nothing is stored.
func TestSiteBroadcastsCreateRefusesAForeignSegmentOrIntegration(t *testing.T) {
	for name, change := range map[string]func(form *siteapi.SiteCreateEmailBroadcastInput){
		"segment": func(form *siteapi.SiteCreateEmailBroadcastInput) {
			form.SegmentID = siteapi.NewOptEntityID(eid(fixtures.SegmentGlobexID))
		},
		"integration": func(form *siteapi.SiteCreateEmailBroadcastInput) {
			form.IntegrationID = siteapi.NewOptNilEntityID(eid(fixtures.IntegrationGlobexID))
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewBroadcastForm(gofakeit.New(1))
			form.Name = "forged"
			change(form)

			_, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			stored := env.Unscoped.Broadcast.Query().Where(broadcast.Name("forged")).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

func TestSiteBroadcastsUpdateRefusesAForeignSegmentOrIntegration(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(form *siteapi.SiteUpdateEmailBroadcastInput)
		fields []string
	}{
		"segment": {func(form *siteapi.SiteUpdateEmailBroadcastInput) {
			form.SegmentID = siteapi.NewNilEntityID(eid(fixtures.SegmentGlobexID))
		}, nil}, // refused on the form as a whole
		"integration": {func(form *siteapi.SiteUpdateEmailBroadcastInput) {
			form.IntegrationID = siteapi.NewNilEntityID(eid(fixtures.IntegrationGlobexID))
		}, []string{"integrationId"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
			form := fakeBroadcastForm(gofakeit.New(1))
			tc.change(form)

			_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.ElementsMatch(t, tc.fields, lo.Keys(refused.Fields))
			stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID)
			assert.Equal(t, fixtures.BroadcastDraftName, stored.Name)
			assert.Equal(t, new(int64(fixtures.SegmentAllContactsAcmeID)), stored.SegmentID)
			assert.Nil(t, stored.IntegrationID)
		})
	}
}
