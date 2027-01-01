package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Broadcast that left draft is not edited.
func TestSiteBroadcastsUpdateRefusesASendingBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSendingID)}
	form := fakeBroadcastForm(gofakeit.New(1))

	_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSiteBroadcastsScheduleRefusesASendingBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSendingID)}
	form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}

	_, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSiteBroadcastsSendRefusesABroadcastAlreadySent(t *testing.T) {
	for name, id := range map[string]int64{"sending": fixtures.BroadcastSendingID, "sent": fixtures.BroadcastSentID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)}
			form := &siteapi.RevisionInput{Revision: 1}

			_, err := john.SiteBroadcastsSend(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
		})
	}
}

// A Broadcast of another Workspace is invisible.
func TestSiteBroadcastsGetDoesNotFindAnotherWorkspacesBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastGlobexID)}

	_, err := john.SiteEmailBroadcastsGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteBroadcastsDoNotFindABroadcastTheWorkspaceLacks(t *testing.T) {
	type call func(ctx context.Context, john *siteapi.Client, id siteapi.EntityID) error
	acme := eid(fixtures.AcmeID)
	for name, act := range map[string]call{
		"sent": func(ctx context.Context, john *siteapi.Client, id siteapi.EntityID) error {
			_, err := john.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: 1}, siteapi.SiteBroadcastsSendParams{WorkspaceID: acme, BroadcastID: id})
			return err
		},
		"scheduled": func(ctx context.Context, john *siteapi.Client, id siteapi.EntityID) error {
			form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}
			_, err := john.SiteBroadcastsSchedule(ctx, form, siteapi.SiteBroadcastsScheduleParams{WorkspaceID: acme, BroadcastID: id})
			return err
		},
		"reviewed": func(ctx context.Context, john *siteapi.Client, id siteapi.EntityID) error {
			_, err := john.SiteBroadcastsReview(ctx, siteapi.SiteBroadcastsReviewParams{WorkspaceID: acme, BroadcastID: id})
			return err
		},
	} {
		for whose, id := range map[string]int64{"another Workspace's": fixtures.BroadcastGlobexID, "no such Broadcast": 999999} {
			t.Run(name+"/"+whose, func(t *testing.T) {
				env := testhelper.Setup(t)
				john := env.SiteActor(t, fixtures.OwnerJohnEmail)
				before := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastGlobexID).String()

				err := act(t.Context(), john, eid(id))

				testhelper.SiteRefusal(t, err, http.StatusNotFound)
				after := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastGlobexID).String()
				assert.Equal(t, before, after)
			})
		}
	}
}

// SqLists holds six Broadcasts, listed newest first: the three SMS ones, the Telegram one, the two email ones.
func TestSiteBroadcastsListPaginates(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	params := siteapi.SiteBroadcastsListParams{WorkspaceID: eid(fixtures.SqListsID), Page: siteapi.NewOptInt32(2), PageSize: siteapi.NewOptInt32(2)}

	page, err := owner.SiteBroadcastsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.BroadcastSqListsSmsOneID, fixtures.BroadcastSqListsTelegramID}, broadcastIDs(page.Items), "the third and fourth Broadcasts")
	assert.Equal(t, int32(2), page.Page)
	assert.Equal(t, int32(6), page.TotalItems)
	assert.Equal(t, int32(3), page.TotalPages)
}

func TestSiteBroadcastsTestSendDeliversPreview(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: "preview@example.com"}

	_, err := john.SiteEmailBroadcastsTestSend(t.Context(), form, params)

	require.NoError(t, err)
	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.Equal(t, []string{"preview@example.com"}, recipients)
}
