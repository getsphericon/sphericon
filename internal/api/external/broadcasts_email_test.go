package external_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An email Broadcast over the API, created, read, updated and test sent through email's own
// endpoints (ADR 0210). What every Channel shares (the list, Segment, Schedule, the report) stays on
// /broadcasts.

// jsonKeys are the keys of the JSON object v writes, sorted.
func jsonKeys(t *testing.T, v json.Marshaler) []string {
	t.Helper()
	raw := testhelper.JSONOf(t, v)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(raw), &fields))
	keys := lo.Keys(fields)
	slices.Sort(keys)
	return keys
}

// An email Broadcast's read holds email's content only, and names no Channel beside it: its path
// already fixes it.
func TestExternalEmailBroadcastReadHoldsOnlyEmailFields(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	read, err := c.BroadcastsEmailGet(t.Context(), externalapi.BroadcastsEmailGetParams{ID: draftBroadcast})
	require.NoError(t, err)
	resource, content := jsonKeys(t, read), jsonKeys(t, &read.Content)

	assert.Equal(t, fixtures.BroadcastDraftName, read.Name)
	assert.Empty(t, lo.Intersect(resource, []string{"channel", "recipients", "unsent"}))
	assert.Equal(t, []string{"body", "channel", "doc", "fromEmail", "fromName", "previewText", "style", "subject"}, content)
}

// An email create that names no content takes email's defaults: an empty subject and body, the Brand
// kit's style, and the Integration's From, which no From of its own names.
func TestExternalEmailBroadcastCreateWithoutContentTakesEmailsDefaults(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	created, err := c.BroadcastsEmailCreate(t.Context(), &externalapi.CreateEmailBroadcastInput{Name: "Spring"})

	require.NoError(t, err)
	kit, err := env.ExternalScoped(t, apitokens.ScopeTemplatesRead).BrandKitGet(t.Context())
	require.NoError(t, err)
	assert.Equal(t, externalapi.EmailBroadcastContent{
		Channel: externalapi.EmailBroadcastContentChannelEmail,
		Style: externalapi.MessageStyle{
			BackgroundColor: kit.BackgroundColor, TextColor: kit.TextColor, AccentColor: kit.AccentColor, ButtonTextColor: kit.ButtonTextColor,
			HeadingFont: kit.HeadingFont, BodyFont: kit.BodyFont, ButtonRadius: kit.ButtonRadius,
		},
		FromName: externalapi.NilString{Null: true}, FromEmail: externalapi.NilEmailAddress{Null: true},
	}, created.Content)
	assert.True(t, created.SegmentId.Null, "the audience is chosen later (ADR 0202)")
}

// A Broadcast of another Channel is not found through email's endpoints: Acme's SMS draft and its
// Telegram draft are read, renamed and test sent through them as one that does not exist, and stay
// as they were.
func TestExternalEmailEndpointsDoNotFindABroadcastOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	env.AcmeTwilio(t)
	c := env.ExternalScoped(t, authorScopes...)
	rename := func(id int64) error {
		_, err := c.BroadcastsEmailUpdate(ctx, &externalapi.UpdateEmailBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(ctx, t, id)), Name: externalapi.NewOptName("Renamed")},
			externalapi.BroadcastsEmailUpdateParams{ID: entityIDString(id)})
		return err
	}
	testSend := func(id int64) error {
		_, err := c.BroadcastsEmailTestSend(ctx, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"}, externalapi.BroadcastsEmailTestSendParams{ID: entityIDString(id)})
		return err
	}

	_, readSMS := c.BroadcastsEmailGet(ctx, externalapi.BroadcastsEmailGetParams{ID: entityIDString(fixtures.BroadcastSmsDraftID)})
	_, readTelegram := c.BroadcastsEmailGet(ctx, externalapi.BroadcastsEmailGetParams{ID: entityIDString(fixtures.BroadcastTelegramDraftID)})
	renamedSMS := rename(fixtures.BroadcastSmsDraftID)
	renamedTelegram := rename(fixtures.BroadcastTelegramDraftID)
	sentSMS := testSend(fixtures.BroadcastSmsDraftID)
	sentTelegram := testSend(fixtures.BroadcastTelegramDraftID)

	testhelper.ExternalRefusal(t, readSMS, http.StatusNotFound)
	testhelper.ExternalRefusal(t, readTelegram, http.StatusNotFound)
	testhelper.ExternalRefusal(t, renamedSMS, http.StatusNotFound)
	testhelper.ExternalRefusal(t, renamedTelegram, http.StatusNotFound)
	testhelper.ExternalRefusal(t, sentSMS, http.StatusNotFound)
	testhelper.ExternalRefusal(t, sentTelegram, http.StatusNotFound)
	assert.Equal(t, fixtures.BroadcastSmsDraftName, env.DB.Broadcast.GetX(ctx, fixtures.BroadcastSmsDraftID).Name, "the SMS draft is left as it was")
	assert.Equal(t, fixtures.BroadcastTelegramDraftName, env.DB.Broadcast.GetX(ctx, fixtures.BroadcastTelegramDraftID).Name, "the Telegram draft is left as it was")
	mails := env.CustomerMail.Messages()
	assert.Empty(t, mails)
	texts := env.Twilio.Messages()
	assert.Empty(t, texts)
}
