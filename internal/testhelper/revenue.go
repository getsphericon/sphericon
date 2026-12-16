package testhelper

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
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
// first text Twilio got for them, and records their click.
func (env *TestEnv) FollowTextLink(t *testing.T, phone string) {
	t.Helper()
	text, found := lo.Find(env.Twilio.Messages(), func(m twiliotest.Message) bool { return m.To == phone })
	require.True(t, found, "no text was sent to %s", phone)
	env.followLinkOf(t, text)
}

// followLinkOf follows the first Short tracked link of the text in a person's browser.
func (env *TestEnv) followLinkOf(t *testing.T, text twiliotest.Message) {
	t.Helper()
	phone := text.To
	link := shortLink.FindStringSubmatch(text.Body)
	require.NotNil(t, link, "the text to %s has no Short tracked link", phone)
	env.followShortPath(t, link[1])
}

// FollowShortLink follows, in a person's browser, the Short tracked link with the token (a
// tracked_links row), and records the click.
func (env *TestEnv) FollowShortLink(t *testing.T, token string) {
	t.Helper()
	env.followShortPath(t, "/c/"+token)
}

// followShortPath follows the Short tracked link at path in a person's browser.
func (env *TestEnv) followShortPath(t *testing.T, path string) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req.Header.Set("User-Agent", personBrowser)
	req.Header.Set("X-Forwarded-For", "192.0.2.10")
	res := env.Serve(req)
	require.Equal(t, http.StatusFound, res.Code)
}

// ShopOrder sends an order Event of the person at phone to the Workspace through /api, as a shop
// does, with its properties as raw JSON, and works it into its Order.
func (env *TestEnv) ShopOrder(t *testing.T, workspaceID int64, phone, action string, properties map[string]string) {
	t.Helper()
	env.shopEvent(t, workspaceID, phone, action, properties)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
}

// ShopEmailOrder is ShopOrder for the person at the email address.
func (env *TestEnv) ShopEmailOrder(t *testing.T, workspaceID int64, email, action string, properties map[string]string) {
	t.Helper()
	env.shopEventOf(t, workspaceID, externalapi.EventInput{SubjectId: "shopper-" + email, Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)), Action: action}, properties)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
}

// ShopEmailEvent is ShopEvent for the person at the email address.
func (env *TestEnv) ShopEmailEvent(t *testing.T, workspaceID int64, email, action string) {
	t.Helper()
	env.ShopEmailEvents(t, workspaceID, []string{email}, action)
}

// ShopEmailEvents is ShopEmailEvent for each person at the email addresses, sent to /api as one
// request and worked together, so the Automations they start run once over all of them.
func (env *TestEnv) ShopEmailEvents(t *testing.T, workspaceID int64, emails []string, action string) {
	t.Helper()
	events := make([]externalapi.EventInput, len(emails))
	for i, email := range emails {
		events[i] = externalapi.EventInput{SubjectId: "shopper-" + email, Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)), Action: action}
	}
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeEventsWrite))
	require.NoError(t, RecordEvents(t.Context(), shop, &externalapi.RecordEventsInput{Events: events}))
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, env.unfencedSteps())
}

// ShopEvent sends an Event of the person at phone to the Workspace through /api, as a shop does, and
// works the Automations it starts, so the messages of their first Steps go out.
func (env *TestEnv) ShopEvent(t *testing.T, workspaceID int64, phone, action string) {
	t.Helper()
	env.shopEvent(t, workspaceID, phone, action, nil)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, env.unfencedSteps())
}

// unfencedSteps is the step execution on the env's clock without the run fence: the fence takes the
// run's row on a transaction of its own, which waits on the test's transaction for ever.
func (env *TestEnv) unfencedSteps() *automations.StepExecution {
	unfenced := func(ctx context.Context, _ *ent.Scoped, _ int64, effect func(context.Context) error) error {
		return effect(ctx)
	}
	return automations.NewStepExecution(env.Bus, Module[*outboundmessages.Module](env), Module[*contacts.Module](env), Module[*notifies.Module](env), nil,
		unfenced, env.Cipher, nil, Module[app.Clock](env))
}

// shopEvent sends an Event of the person at phone to the Workspace through /api, with its properties
// as raw JSON.
func (env *TestEnv) shopEvent(t *testing.T, workspaceID int64, phone, action string, properties map[string]string) {
	t.Helper()
	env.shopEventOf(t, workspaceID, externalapi.EventInput{SubjectId: "shopper-" + phone, Phone: externalapi.NewOptNilString(phone), Action: action}, properties)
}

// shopEventOf sends the Event to the Workspace through /api as its shop does, with the properties as
// raw JSON.
func (env *TestEnv) shopEventOf(t *testing.T, workspaceID int64, ev externalapi.EventInput, properties map[string]string) {
	t.Helper()
	raw := make(externalapi.JsonObject, len(properties))
	for k, v := range properties {
		raw[k] = jx.Raw(v)
	}
	ev.Properties = externalapi.NewOptNilJsonObject(raw)
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeEventsWrite))
	require.NoError(t, RecordEvents(t.Context(), shop, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{ev}}))
}

// TurnTrackingDefaultOff has the Owner at ownerEmail turn the Workspace's Engagement tracking default
// to dont_track on /site, and works the withdrawal it queues: the messages already sent to a
// Destination without a granted lose their tracking (ADR 0120).
func (env *TestEnv) TurnTrackingDefaultOff(t *testing.T, ownerEmail string, workspaceID int64) {
	t.Helper()
	owner := env.SiteActor(t, ownerEmail)
	// test writes: the helper is the Owner's default switch whose withdrawal callers assert
	_, err := owner.SiteWorkspacesSetEngagementTrackingDefault(t.Context(), &siteapi.SiteSetEngagementTrackingDefaultInput{
		EngagementTrackingDefault: siteapi.EngagementTrackingDecisionDontTrack,
	}, siteapi.SiteWorkspacesSetEngagementTrackingDefaultParams{WorkspaceId: EID[siteapi.EntityId](workspaceID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, outboundmessages.WithdrawUngrantedArgs{})
}
