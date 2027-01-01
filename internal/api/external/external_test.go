package external_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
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
	envelopes := env.QueuedEnvelopes(t, events.NameCollected)
	out := make([]collectedRow, 0, len(envelopes))
	for i := range envelopes {
		envlp := &envelopes[i]
		decoded, err := env.Bus.Registry().Decode(*envlp)
		require.NoError(t, err)
		ce, ok := decoded.(*events.CollectedEvent)
		require.Truef(t, ok, "got %T", decoded)
		out = append(out, collectedRow{envelope: *envlp, event: ce})
	}
	return out
}

func TestExternalContactsCreate(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	form := &externalapi.CreateContactInput{
		Email:     externalapi.NewOptNilEmailAddress("new@example.com"),
		FirstName: externalapi.NewOptNilContactName("New"),
	}

	created, err := c.ContactsCreate(t.Context(), form, externalapi.ContactsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilEmailAddress("new@example.com"), created.Response.Email)
	stored := env.Unscoped.Contact.GetX(t.Context(), testhelper.Key(created.Response.ID))
	assert.Equal(t, "new@example.com", stored.Email.String())
	assert.Equal(t, "New", *stored.FirstName)
}

func TestExternalContactsGet(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	params := externalapi.ContactsGetParams{ContactID: entityIDString(fixtures.ContactAliceID)}

	read, err := c.ContactsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilEmailAddress(externalapi.EmailAddress(fixtures.ContactAliceEmail)), read.Response.Email)
}

func TestExternalContactsDelete(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsErase)
	params := externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactAliceID)}

	err := c.ContactsDelete(t.Context(), params)

	require.NoError(t, err)
	left, err := env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactAliceID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, left)
}

// A contact created through /api enrolls into Automations like a UI-created one:
// it publishes contact.created in the same transaction.
func TestExternalContactsCreatePublishesContactCreated(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	form := &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("published@example.com")}

	created, err := c.ContactsCreate(t.Context(), form, externalapi.ContactsCreateParams{})

	require.NoError(t, err)
	published := env.QueuedMatching(t, systemevent.ContactCreated, map[string]any{"email": "published@example.com"})
	publishedIDs := lo.Map(published, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["contactId"]) })
	assert.Equal(t, []string{strconv.FormatInt(testhelper.Key(created.Response.ID), 10)}, publishedIDs, "contact.created published once")
}

func TestExternalRefusesACallWithoutAValidToken(t *testing.T) {
	for name, bearer := range map[string]string{"no token": "", "a token that is none": "omtk_deadbeef_invalidsecret"} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			caller := env.ExternalWithToken(t, bearer)

			_, err := caller.ContactsList(t.Context(), externalapi.ContactsListParams{})

			testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
		})
	}
}

func TestExternalAReadOnlyTokenCreatesNoContact(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	form := &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("x@example.com")}

	_, err := reader.ContactsCreate(t.Context(), form, externalapi.ContactsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	stored := contactsWith(t, env, "x@example.com")
	assert.Empty(t, stored)
}

func TestExternalAReadOnlyTokenReadsContacts(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := reader.ContactsList(t.Context(), externalapi.ContactsListParams{})

	require.NoError(t, err)
}

// TestExternalEventsCreate verifies a batch ingest publishes events scoped to the
// token's workspace with all optional fields mapped — reading what was queued afterwards
// is what catches the NOT-NULL workspace_id bug (a bare 204 assertion would not).
func TestExternalEventsCreate(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	occurred := eventsNow.Add(-time.Hour) // inside the live window
	form := &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{
			{
				SubjectID:  externalapi.NewOptNilString("user:dave@example.com"),
				Action:     "signup",
				Email:      externalapi.NewOptNilEmailAddress("dave@example.com"),
				OccurredAt: externalapi.NewOptNilTimestamp(externalapi.Timestamp(occurred)),
				Properties: externalapi.NewOptNilJSONObject(externalapi.JSONObject{
					"plan":   jx.Raw(`"pro"`),
					"amount": jx.Raw(`42`),
				}),
			},
			{SubjectID: externalapi.NewOptNilString("user:erin@example.com"), Action: "login"},
		},
	}

	// test writes: recording the Events is the operation under test: what is published is asserted
	err := testhelper.RecordEvents(t.Context(), c, form)

	require.NoError(t, err)
	rows := queuedCollected(t, env)
	subjects := lo.Map(rows, func(r collectedRow, _ int) string { return r.event.SubjectID })
	require.ElementsMatch(t, []string{"user:dave@example.com", "user:erin@example.com"}, subjects)
	workspaces := lo.Map(rows, func(r collectedRow, _ int) int64 { return r.envelope.WorkspaceID })
	assert.Equal(t, []int64{fixtures.AcmeID, fixtures.AcmeID}, workspaces, "the token belongs to Acme")
	byID := lo.KeyBy(rows, func(r collectedRow) string { return r.event.SubjectID })
	dave := byID["user:dave@example.com"].event
	assert.Equal(t, "signup", dave.Action)
	assert.Equal(t, "dave@example.com", dave.Email)
	assert.True(t, dave.OccurredAt.Equal(occurred))
	assert.Equal(t, map[string]any{"plan": "pro", "amount": float64(42)}, dave.Properties)
	assert.Equal(t, "login", byID["user:erin@example.com"].event.Action)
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
	stored := env.StoredEvents(t, "spreadsheet.row_added")
	subjects := lo.Map(stored, func(e *ent.Event, _ int) string { return e.SubjectID })
	assert.Equal(t, []string{"customer-42"}, subjects)
}
