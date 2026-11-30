package testhelper

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/jobs"
)

// Revenue as a shop earns it (ADR 0064): a person follows a tracked link of a message they were
// sent, and the shop reports their Order through /api. The reports read what the credit made of it.

// personBrowser is a person's browser following a link, never software reading it (ADR 0053).
const personBrowser = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"

// shortLink is a Short tracked link inside a text: its `/c/<token>` path is the submatch.
var shortLink = regexp.MustCompile(`https?://[^/\s]+(/c/[A-Za-z0-9_-]{11})\b`)

// FollowTextLink has the person at phone follow, in a browser, the first Short tracked link of the
// text Twilio got for them, and records their click.
func (env *TestEnv) FollowTextLink(t *testing.T, phone string) {
	t.Helper()
	text, found := lo.Find(env.Twilio.Messages(), func(m twiliotest.Message) bool { return m.To == phone })
	require.True(t, found, "no text was sent to %s", phone)
	link := shortLink.FindStringSubmatch(text.Body)
	require.Len(t, link, 2, "the text to %s has no Short tracked link", phone)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, link[1], nil)
	req.Header.Set("User-Agent", personBrowser)
	req.Header.Set("X-Forwarded-For", "192.0.2.10")
	res := env.Serve(req)
	require.Equal(t, http.StatusFound, res.Code)
}

// ShopOrder sends an order Event of the person at phone to the Workspace through /api, as a shop
// does, with its properties as raw JSON, and works it into its Order.
func (env *TestEnv) ShopOrder(t *testing.T, workspaceID int64, phone, action string, properties map[string]string) {
	t.Helper()
	raw := make(externalapi.JsonObject, len(properties))
	for k, v := range properties {
		raw[k] = jx.Raw(v)
	}
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeEventsWrite))
	err := shop.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{
		SubjectId:  "shopper-" + phone,
		Phone:      externalapi.NewOptNilString(phone),
		Action:     action,
		Properties: externalapi.NewOptNilJsonObject(raw),
	}}})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
}
