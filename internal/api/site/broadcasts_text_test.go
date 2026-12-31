package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// unsendableTexts are drafts of Acme whose text their Channel cannot send, and what the refusal says.
var unsendableTexts = map[string]struct {
	id     int64
	reason string
}{
	"a blank SMS text":         {fixtures.BroadcastSmsBlankDraftID, "the text is empty"},
	"a Telegram text too long": {fixtures.BroadcastTelegramTooLongDraftID, "4097 characters long, Telegram takes 4096"},
}

// A text its Channel cannot send is refused at variants[0].text (ADR 0203), by the review the Send and
// Schedule confirmation shows and by Send and Schedule themselves, so the editor places it on the
// text input. The refusal keeps what it measured.
func TestSiteBroadcastsScheduleRefusesATextItsChannelCannotSend(t *testing.T) {
	for name, tc := range unsendableTexts {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(tc.id)}
			form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}

			_, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields["variants[0].text"], tc.reason)
		})
	}
}

func TestSiteBroadcastsSendRefusesATextItsChannelCannotSend(t *testing.T) {
	for name, tc := range unsendableTexts {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(tc.id)}
			form := &siteapi.RevisionInput{Revision: 1}

			_, err := john.SiteBroadcastsSend(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields["variants[0].text"], tc.reason)
		})
	}
}

// The review lists the same refusal, at the same field, and is answered.
func TestSiteBroadcastsReviewListsATextItsChannelCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for name, tc := range unsendableTexts {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(tc.id)}

			review, err := john.SiteBroadcastsReview(t.Context(), params)

			require.NoError(t, err)
			fields := lo.Map(review.Refusals, func(r siteapi.SiteReviewRefusal, _ int) string { return r.Field.Value })
			require.Equal(t, []string{"variants[0].text"}, fields)
			assert.Contains(t, review.Refusals[0].Message, tc.reason)
		})
	}
}
