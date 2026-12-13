package site_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A text its Channel cannot send is refused at content.text (ADR 0203), by the review the Send and
// Schedule confirmation shows and by Send and Schedule themselves, so the editor places it on the
// text input and the confirmation does not open. The refusal keeps what it measured.
func TestSiteBroadcastTextItsChannelCannotSendIsRefusedAtTheText(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.AcmeTwilio(t)
	bot := env.AcmeTelegram(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	botID := idStr(testhelper.Key(bot.Integration.ID))
	long, err := createTelegramBroadcast(t, c, siteapi.TelegramBroadcastContentInput{Text: siteapi.NewOptString(strings.Repeat("é", 4097))}, &botID)
	require.NoError(t, err)
	revision := func(id siteapi.EntityId) siteapi.Revision {
		return siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(id)))
	}
	operations := map[string]func(id siteapi.EntityId) error{
		"review": func(id siteapi.EntityId) error {
			_, err := c.SiteBroadcastsReview(ctx, siteapi.SiteBroadcastsReviewParams{WorkspaceId: acme(), ID: id})
			return err
		},
		"schedule": func(id siteapi.EntityId) error {
			_, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: revision(id), ScheduledAt: testhelper.SiteLocal(time.Now().Add(time.Hour))},
				siteapi.SiteBroadcastsScheduleParams{WorkspaceId: acme(), ID: id})
			return err
		},
		"send": func(id siteapi.EntityId) error {
			_, err := c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: revision(id)}, siteapi.SiteBroadcastsSendParams{WorkspaceId: acme(), ID: id})
			return err
		},
	}
	broadcasts := map[string]struct {
		id     siteapi.EntityId
		detail string
	}{
		"a blank SMS text":         {idStr(fixtures.BroadcastSmsBlankDraftID), "the text is empty"},
		"a Telegram text too long": {long.ID, "4097"},
	}

	for name, op := range operations {
		for what, b := range broadcasts {
			t.Run(name+" of "+what, func(t *testing.T) {
				refused := testhelper.SiteRefusal(t, op(b.id), http.StatusBadRequest)
				details := testhelper.FieldDetails(refused.Errors)
				require.Contains(t, details, testhelper.FieldPointer("content.text"), "the refusal is placed on the text")
				assert.Contains(t, details[testhelper.FieldPointer("content.text")][0], b.detail)
			})
		}
	}
}
