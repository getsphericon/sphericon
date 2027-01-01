package testhelper

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// Revenue as a shop earns it (ADR 0064): a person follows a tracked link of a message they were
// sent, and the shop reports their Order through /api. The reports read what the credit made of it.

// personBrowser is a person's browser following a link, never software reading it (ADR 0053).
const personBrowser = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"

// FollowShortLink follows, in a person's browser, the Short tracked link with the token (a
// tracked_links row), and records the click.
func (env *TestEnv) FollowShortLink(t *testing.T, token string) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, paths.ShortLinkEndpoint.Link(token).String(), nil)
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
	env.shopEventOf(t, workspaceID, externalapi.EventInput{SubjectID: externalapi.NewOptNilString("shopper-" + email), Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)), Action: action}, properties)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
}

// ShopEmailEvents is ShopEvent for each person at the email addresses, sent to /api as one
// request and worked together, so the Automations they start run once over all of them.
func (env *TestEnv) ShopEmailEvents(t *testing.T, workspaceID int64, emails []string, action string) {
	t.Helper()
	events := make([]externalapi.EventInput, len(emails))
	for i, email := range emails {
		events[i] = externalapi.EventInput{SubjectID: externalapi.NewOptNilString("shopper-" + email), Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)), Action: action}
	}
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeEventsWrite))
	require.NoError(t, RecordEvents(t.Context(), shop, &externalapi.RecordEventsInput{Events: events}))
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, env.Steps())
}

// ShopEvent sends an Event of the person at phone to the Workspace through /api, as a shop does, and
// works the Automations it starts, so the messages of their first Steps go out.
func (env *TestEnv) ShopEvent(t *testing.T, workspaceID int64, phone, action string) {
	t.Helper()
	env.shopEvent(t, workspaceID, phone, action, nil)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, env.Steps())
}

// shopEvent sends an Event of the person at phone to the Workspace through /api, with its properties
// as raw JSON.
func (env *TestEnv) shopEvent(t *testing.T, workspaceID int64, phone, action string, properties map[string]string) {
	t.Helper()
	env.shopEventOf(t, workspaceID, externalapi.EventInput{SubjectID: externalapi.NewOptNilString("shopper-" + phone), Phone: externalapi.NewOptNilString(phone), Action: action}, properties)
}

// shopEventOf sends the Event to the Workspace through /api as its shop does, with the properties as
// raw JSON.
func (env *TestEnv) shopEventOf(t *testing.T, workspaceID int64, ev externalapi.EventInput, properties map[string]string) {
	t.Helper()
	raw := make(externalapi.JSONObject, len(properties))
	for k, v := range properties {
		raw[k] = jx.Raw(v)
	}
	ev.Properties = externalapi.NewOptNilJSONObject(raw)
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeEventsWrite))
	require.NoError(t, RecordEvents(t.Context(), shop, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{ev}}))
}

// TurnTrackingDefaultOff has the Owner at ownerEmail turn the Workspace's Engagement tracking default
// to dont_track on /ui, and works the withdrawal it queues: the messages already sent to a
// Destination without a granted lose their tracking (ADR 0120).
func (env *TestEnv) TurnTrackingDefaultOff(t *testing.T, ownerEmail string, workspaceID int64) {
	t.Helper()
	owner := env.SiteActor(t, ownerEmail)
	// test writes: the helper is the Owner's default switch whose withdrawal callers assert
	_, err := owner.SiteWorkspacesSetEngagementTrackingDefault(t.Context(), &siteapi.SiteSetEngagementTrackingDefaultInput{
		EngagementTrackingDefault: siteapi.EngagementTrackingDecisionDontTrack,
	}, siteapi.SiteWorkspacesSetEngagementTrackingDefaultParams{WorkspaceID: EID[siteapi.EntityID](workspaceID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, outboundmessages.WithdrawUngrantedArgs{})
}
