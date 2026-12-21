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

// A text its Channel cannot send is refused at content.text (ADR 0203), by the review the Send and
// Schedule confirmation shows and by Send and Schedule themselves, so the editor places it on the
// text input. The refusal keeps what it measured.
func TestSiteBroadcastTextItsChannelCannotSendIsRefusedAtTheText(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.AcmeTwilio(t)
	env.AcmeTelegram(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	text := testhelper.FieldPointer("content.text")
	revision := func(id siteapi.EntityID) siteapi.Revision {
		return siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(id)))
	}
	operations := map[string]func(id siteapi.EntityID) error{
		"schedule": func(id siteapi.EntityID) error {
			_, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: revision(id), Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
				siteapi.SiteBroadcastsScheduleParams{WorkspaceID: acme(), BroadcastID: id})
			return err
		},
		"send": func(id siteapi.EntityID) error {
			_, err := c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: revision(id)}, siteapi.SiteBroadcastsSendParams{WorkspaceID: acme(), BroadcastID: id})
			return err
		},
	}
	broadcasts := map[string]struct {
		id     siteapi.EntityID
		detail string
	}{
		"a blank SMS text":         {idStr(fixtures.BroadcastSmsBlankDraftID), "the text is empty"},
		"a Telegram text too long": {idStr(fixtures.BroadcastTelegramTooLongDraftID), "4097 characters long, Telegram takes 4096"},
	}

	for name, op := range operations {
		for what, b := range broadcasts {
			t.Run(name+" of "+what, func(t *testing.T) {
				err := op(b.id)

				refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
				details := testhelper.FieldDetails(refused.Errors)
				require.Contains(t, details, text, "the refusal is placed on the text")
				assert.Contains(t, details[text][0], b.detail)
			})
		}
	}
}

// The review lists the same refusal beside the others, at the same field, and is answered.
func TestSiteBroadcastReviewListsTheTextItsChannelCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTwilio(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	review, err := c.SiteBroadcastsReview(t.Context(), siteapi.SiteBroadcastsReviewParams{WorkspaceID: acme(), BroadcastID: idStr(fixtures.BroadcastSmsBlankDraftID)})

	require.NoError(t, err)
	assert.Equal(t, []string{"/content/text"}, lo.Map(review.Refusals, func(r siteapi.ReviewRefusal, _ int) string { return r.Field.Value }))
	assert.Contains(t, review.Refusals[0].Message, "the text is empty")
}
