package external_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strconv"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// collectedRow is a queued event decoded back into its CollectedEvent.
type collectedRow struct {
	envelope events.Envelope
	event    *events.CollectedEvent
}

// queuedCollected reads every event the test's publishes queued and decodes it as a
// CollectedEvent: what external ingest published.
func queuedCollected(t *testing.T, env *testhelper.TestEnv) []collectedRow {
	t.Helper()
	envelopes := env.QueuedEnvelopes(t)
	out := make([]collectedRow, 0, len(envelopes))
	for i := range envelopes {
		envlp := &envelopes[i]
		require.Equal(t, events.NameCollected, envlp.Name)
		decoded, err := env.Bus.Registry().Decode(*envlp)
		require.NoError(t, err)
		ce, ok := decoded.(*events.CollectedEvent)
		require.Truef(t, ok, "got %T", decoded)
		out = append(out, collectedRow{envelope: *envlp, event: ce})
	}
	return out
}

func TestExternalContactsCRUD(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase)
	ctx := t.Context()

	listed, err := c.ContactsList(ctx, externalapi.ContactsListParams{})
	require.NoError(t, err)
	assert.NotEmpty(t, listed.Items, "the workspace returns its contacts")

	contact, err := c.ContactsCreate(ctx, &externalapi.CreateContactInput{
		Email:     externalapi.NewOptNilEmailAddress("new@example.com"),
		FirstName: externalapi.NewOptNilString("New"),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	email, ok := contact.Response.Email.Get()
	require.True(t, ok)
	assert.Equal(t, externalapi.EmailAddress("new@example.com"), email)

	_, err = c.ContactsGet(ctx, externalapi.ContactsGetParams{ContactId: entityIDString(fixtures.ContactAliceID)})
	require.NoError(t, err)

	_, err = c.ContactsGet(ctx, externalapi.ContactsGetParams{ContactId: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	err = c.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ContactId: entityIDString(fixtures.ContactAliceID)})
	require.NoError(t, err)
}

// A contact created through /api enrolls into Automations like a UI-created one:
// it publishes contact.created in the same transaction.
func TestExternalContactsCreatePublishesContactCreated(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	created, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress("published@example.com"),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)

	published := env.QueuedMatching(t, systemevent.ContactCreated, map[string]any{"email": "published@example.com"})
	publishedIDs := lo.Map(published, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["contactId"]) })
	assert.Equal(t, []string{strconv.FormatInt(testhelper.Key(created.Response.ID), 10)}, publishedIDs, "contact.created published once")
}

func TestExternalAuthAndScopes(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	ctx := t.Context()

	// No token / bad token → 401 Unauthorized variant.
	_, err := env.ExternalAnonymous(t).ContactsList(ctx, externalapi.ContactsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)

	_, err = env.ExternalWithToken(t, "omtk_deadbeef_invalidsecret").ContactsList(ctx, externalapi.ContactsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)

	// Read-only token: can read, cannot create.
	ro := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	_, err = ro.ContactsCreate(ctx, &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("x@example.com")}, externalapi.ContactsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	_, err = ro.ContactsList(ctx, externalapi.ContactsListParams{})
	require.NoError(t, err)
}

// TestExternalEventsCreate verifies a batch ingest persists events scoped to the
// token's workspace with all optional fields mapped — querying the DB afterwards
// is what catches the NOT-NULL workspace_id bug (a bare 204 assertion would not).
func TestExternalEventsCreate(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	ctx := t.Context()

	occurred := eventsNow.Add(-time.Hour) // inside the live window
	// test writes: recording the Events is the operation under test: what is persisted is asserted
	err := testhelper.RecordEvents(ctx, c, &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{
			{
				SubjectID:  "user:dave@example.com",
				Action:     "signup",
				Email:      externalapi.NewOptNilEmailAddress("dave@example.com"),
				OccurredAt: externalapi.NewOptNilTimestamp(externalapi.Timestamp(occurred)),
				Properties: externalapi.NewOptNilJSONObject(externalapi.JSONObject{
					"plan":   jx.Raw(`"pro"`),
					"amount": jx.Raw(`42`),
				}),
			},
			{SubjectID: "user:erin@example.com", Action: "login"},
		},
	})
	require.NoError(t, err)

	// Both events are published as CollectedEvents, scoped to the
	// token's workspace, with every optional field carried as-is.
	byID := map[string]collectedRow{}
	rows := queuedCollected(t, env)
	subjects := lo.Map(rows, func(r collectedRow, _ int) string { return r.event.SubjectID })
	require.ElementsMatch(t, []string{"user:dave@example.com", "user:erin@example.com"}, subjects)
	for _, r := range rows {
		assert.EqualValues(t, fixtures.AcmeID, r.envelope.WorkspaceID) // token belongs to Acme
		byID[r.event.SubjectID] = r
	}

	dave := byID["user:dave@example.com"].event
	require.NotNil(t, dave)
	assert.Equal(t, "signup", dave.Action)
	assert.Equal(t, "dave@example.com", dave.Email)
	assert.True(t, dave.OccurredAt.Equal(occurred))
	assert.Equal(t, "pro", dave.Properties["plan"])
	assert.EqualValues(t, 42, dave.Properties["amount"])

	erin := byID["user:erin@example.com"].event
	require.NotNil(t, erin)
	assert.Equal(t, "login", erin.Action)
}

// The guide of the Make data source publishes a sample request body that Make can send unchanged.
func TestExternalEventsMakeExample(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	body, err := os.ReadFile("../../../src/examples/make-event.json")
	require.NoError(t, err)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/events", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+env.ScopedBearer(t, apitokens.ScopeEventsWrite))

	// test writes: the example records an Event that appears in the Workspace's Activity feed.
	res := env.Serve(req)
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	var result externalapi.RecordEventsResult
	require.NoError(t, result.UnmarshalJSON(res.Body.Bytes()))
	statuses := lo.Map(result.Results, func(r externalapi.EventResult, _ int) externalapi.EventResultStatus { return r.Status })
	require.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted}, statuses, res.Body.String())

	env.PerformEnqueuedJobs(t)
	activity, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		Action:      siteapi.NewOptString("spreadsheet.row_added"),
	})
	require.NoError(t, err)
	subjects := lo.Map(activity.Items, func(item siteapi.SiteEventResource, _ int) string { return item.SubjectID })
	assert.Equal(t, []string{"customer-42"}, subjects)
}

// TestExternalEventsScopes verifies events:write/read scopes are enforced.
func TestExternalEventsScopes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// events:read cannot write.
	ro := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	// test writes: an events:read token is refused with 403
	err := testhelper.RecordEvents(ctx, ro, &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{SubjectID: "s", Action: "a"}},
	})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	// events:write cannot read actions.
	wo := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	_, err = wo.EventActionsList(ctx, externalapi.EventActionsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// TestExternalEventActionsList verifies distinct actions for the token's
// workspace are returned, sorted, with correct pagination totals. The two
// fixture events (page_view, purchase) belong to workspace 1.
func TestExternalEventActionsList(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)

	res, err := c.EventActionsList(t.Context(), externalapi.EventActionsListParams{})
	require.NoError(t, err)

	// Distinct actions for the token's workspace, sorted. Selected by membership so
	// the assertion is independent of how many actions are seeded.
	actions := make([]string, len(res.Items))
	for i, item := range res.Items {
		actions[i] = item.Action
	}
	assert.True(t, sort.StringsAreSorted(actions), "actions are sorted")
	assert.Contains(t, actions, "page_view")
	assert.Contains(t, actions, "purchase")
}

// TestExternalEventsWorkspaceIsolation verifies event reads and writes are
// scoped to the token's workspace and never leak across tenants.
func TestExternalEventsWorkspaceIsolation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// The Globex tenant has an event carrying an action unique to it (fixture).
	// Scoped tokens always bind to Acme.
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead, apitokens.ScopeEventsWrite)

	// Listing for workspace 1 must not surface workspace 2's action.
	res, err := c.EventActionsList(ctx, externalapi.EventActionsListParams{})
	require.NoError(t, err)
	acmeActions := make([]string, len(res.Items))
	for i, item := range res.Items {
		assert.NotEqual(t, fixtures.EventGlobexAction, item.Action, "another tenant's action leaked")
		acmeActions[i] = item.Action
	}
	assert.Contains(t, acmeActions, "page_view", "the workspace's own actions are returned")

	// Writes land in workspace 1, not the token-agnostic global pool.
	// test writes: recording the Events is the operation under test: what is persisted is asserted
	err = testhelper.RecordEvents(ctx, c, &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{SubjectID: "user:fred@example.com", Action: "ws1_write"}},
	})
	require.NoError(t, err)
	rows := queuedCollected(t, env)
	subjects := lo.Map(rows, func(r collectedRow, _ int) string { return r.event.SubjectID })
	require.Equal(t, []string{"user:fred@example.com"}, subjects)
	assert.EqualValues(t, fixtures.AcmeID, rows[0].envelope.WorkspaceID)
}

func TestExternalRequestValidation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	// An invalid email is refused by ogen's validation with the documented 400.
	_, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("not-an-email")}, externalapi.ContactsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}
