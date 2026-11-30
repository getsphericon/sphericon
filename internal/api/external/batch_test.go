package external_test

import (
	"fmt"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// eventsNow is the clock of the tests that judge an Event's age against the live window.
var eventsNow = time.Date(2026, 10, 19, 12, 0, 0, 0, time.UTC)

func eventsClock() time.Time { return eventsNow }

// A batch mixing new, existing and unidentifiable contacts reports each item and
// lets the valid ones through; only new contacts publish contact.created.
func TestExternalContactsBatchUpsertMixedItems(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	ok, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
		Contacts: []externalapi.UpsertContactInput{
			{Email: externalapi.NewOptNilEmailAddress("batch-new@example.com"), FirstName: externalapi.NewOptNilString("New")},
			{Email: externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail)},
			{FirstName: externalapi.NewOptNilString("Nobody")}, // no alias key
			{SubjectId: externalapi.NewOptNilString("batch-subject-1")},
		},
	})
	require.NoError(t, err)
	indexes := lo.Map(ok.Results, func(r externalapi.ContactBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0, 1, 2, 3}, indexes)

	assert.Equal(t, externalapi.ContactBatchStatusCreated, ok.Results[0].Status)
	assert.True(t, ok.Results[0].ContactId.IsSet())
	assert.Equal(t, externalapi.ContactBatchStatusUpdated, ok.Results[1].Status)
	id, _ := ok.Results[1].ContactId.Get()
	assert.Equal(t, entityIDString(fixtures.ContactAliceID), id)
	assert.Equal(t, externalapi.ContactBatchStatusFailed, ok.Results[2].Status)
	assert.NotEmpty(t, ok.Results[2].Error.Or(""))
	assert.False(t, ok.Results[2].ContactId.IsSet())
	assert.Equal(t, externalapi.ContactBatchStatusCreated, ok.Results[3].Status)

	created := env.QueuedOne(t, systemevent.ContactCreated, map[string]any{"email": "batch-new@example.com"})
	newID, _ := ok.Results[0].ContactId.Get()
	assert.Equal(t, strconv.FormatInt(int64(newID), 10), fmt.Sprint(created.Data["contactId"]))
	aliceCreated := env.QueuedMatching(t, systemevent.ContactCreated, map[string]any{"email": fixtures.ContactAliceEmail})
	assert.Empty(t, aliceCreated)
}

// The address check of the intake (ADR 0117): a new address at a domain without mail fails with
// its reason, a disposable or role address is stored with its warnings.
func TestExternalContactsBatchUpsertChecksAddresses(t *testing.T) {
	r := dnstest.Resolver(t, map[string]mockdns.Zone{
		"mx.test.":        {MX: []net.MX{{Host: "mail.mx.test.", Pref: 10}}},
		"mailinator.com.": {MX: []net.MX{{Host: "mail.mailinator.com.", Pref: 10}}},
	})
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock), testhelper.WithMailResolver(r))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	ok, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
		Contacts: []externalapi.UpsertContactInput{
			{Email: externalapi.NewOptNilEmailAddress("ann@missing.test")},
			{Email: externalapi.NewOptNilEmailAddress("sales@mailinator.com")},
			{Email: externalapi.NewOptNilEmailAddress("bob@mx.test")},
		},
	})
	require.NoError(t, err)
	indexes := lo.Map(ok.Results, func(r externalapi.ContactBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0, 1, 2}, indexes)

	assert.Equal(t, externalapi.ContactBatchStatusFailed, ok.Results[0].Status)
	assert.Equal(t, "the domain of this email address does not accept mail", ok.Results[0].Error.Or(""))
	assert.Empty(t, ok.Results[0].Warnings)
	assert.Equal(t, externalapi.ContactBatchStatusCreated, ok.Results[1].Status)
	assert.Equal(t, []externalapi.ContactBatchWarning{
		externalapi.ContactBatchWarningDisposableEmail, externalapi.ContactBatchWarningRoleEmail,
	}, ok.Results[1].Warnings)
	assert.Equal(t, externalapi.ContactBatchStatusCreated, ok.Results[2].Status)
	assert.Empty(t, ok.Results[2].Warnings)
}

func TestExternalContactsBatchUpsertLimitAndScope(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	ctx := t.Context()

	writer := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	tooMany := make([]externalapi.UpsertContactInput, 1001)
	for i := range tooMany {
		tooMany[i] = externalapi.UpsertContactInput{SubjectId: externalapi.NewOptNilString("limit")}
	}
	_, err := writer.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{Contacts: tooMany})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "more than 1000 items is rejected as a whole")

	reader := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	_, err = reader.ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{
		Contacts: []externalapi.UpsertContactInput{{SubjectId: externalapi.NewOptNilString("x")}},
	})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalEventsBatchSubmitMixedItems(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	ok, err := c.EventsBatchSubmit(t.Context(), &externalapi.RecordEventsBatchInput{
		Events: []externalapi.EventInput{
			{SubjectId: "user:" + fixtures.ContactAliceEmail, Action: "batch_a"},
			{SubjectId: "user:" + fixtures.ContactAliceEmail, Action: "  "}, // blank action
			{SubjectId: "", Action: "batch_c"},                              // blank subject
			{SubjectId: "user:" + fixtures.ContactBobEmail, Action: "batch_d"},
		},
	})
	require.NoError(t, err)
	indexes := lo.Map(ok.Results, func(r externalapi.EventBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0, 1, 2, 3}, indexes)

	want := []externalapi.EventBatchStatus{
		externalapi.EventBatchStatusAccepted, externalapi.EventBatchStatusFailed,
		externalapi.EventBatchStatusFailed, externalapi.EventBatchStatusAccepted,
	}
	statuses := lo.Map(ok.Results, func(r externalapi.EventBatchItemResult, _ int) externalapi.EventBatchStatus { return r.Status })
	assert.Equal(t, want, statuses)
	failed := lo.Filter(ok.Results, func(r externalapi.EventBatchItemResult, _ int) bool {
		return r.Status == externalapi.EventBatchStatusFailed
	})
	failedIndexes := lo.Map(failed, func(r externalapi.EventBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{1, 2}, failedIndexes)
	for _, r := range failed {
		assert.NotEmpty(t, r.Error.Or(""))
	}

	actions := lo.Map(queuedCollected(t, env), func(r collectedRow, _ int) string { return r.event.Action })
	assert.ElementsMatch(t, []string{"batch_a", "batch_d"}, actions, "only the valid items were published")
}

func TestExternalEventsBatchSubmitScope(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsRead)
	_, err := c.EventsBatchSubmit(t.Context(), &externalapi.RecordEventsBatchInput{
		Events: []externalapi.EventInput{{SubjectId: "u", Action: "a"}},
	})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// A backfilled batch is accepted per item and stored as history, which no consumer is handed; a
// client event id rides along as the Event's source id.
func TestExternalEventsBatchBackfill(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	ok, err := c.EventsBatchSubmit(t.Context(), &externalapi.RecordEventsBatchInput{
		Backfill: externalapi.NewOptBool(true),
		Events: []externalapi.EventInput{
			{
				SubjectId: "s-1", Action: "order_paid", ClientEventId: externalapi.NewOptNilString("order-1"),
				OccurredAt: externalapi.NewOptNilTimestamp(externalapi.Timestamp(eventsNow.AddDate(-2, 0, 0))),
			},
		},
	})
	require.NoError(t, err)
	statuses := lo.Map(ok.Results, func(r externalapi.EventBatchItemResult, _ int) externalapi.EventBatchStatus { return r.Status })
	assert.Equal(t, []externalapi.EventBatchStatus{externalapi.EventBatchStatusAccepted}, statuses)

	dedupID := events.DedupKey(events.SourceAPI, fixtures.AcmeID, "order-1")
	stored := env.StoredEvents(t, "order_paid")
	sourceIDs := lo.Map(stored, func(e *ent.Event, _ int) string { return lo.FromPtr(e.SourceID) })
	require.Equal(t, []string{events.NameCollected + ":" + dedupID}, sourceIDs)
	assert.True(t, events.WasHistory(stored[0]))
	queued := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Empty(t, queued, "history reaches no consumer")
}

// The live path refuses history and the system's own actions; the all-or-nothing endpoint
// answers 422 with the reason, and the batch reports it per item.
func TestExternalEventsRefuseHistoryAndReservedActionsOnTheLivePath(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	old := externalapi.NewOptNilTimestamp(externalapi.Timestamp(eventsNow.AddDate(-2, 0, 0)))

	err := c.EventsCreate(t.Context(), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{SubjectId: "s-1", Action: "order_paid", OccurredAt: old}},
	})
	refused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	detail := refused.Detail.Or("")
	assert.Contains(t, detail, "backfill")

	ok, err := c.EventsBatchSubmit(t.Context(), &externalapi.RecordEventsBatchInput{
		Events: []externalapi.EventInput{
			{SubjectId: "s-1", Action: "order_paid", OccurredAt: old},
			{SubjectId: "s-1", Action: systemevent.EmailOpened},
			{SubjectId: "s-1", Action: "order_paid"},
		},
	})
	require.NoError(t, err)
	indexes := lo.Map(ok.Results, func(r externalapi.EventBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0, 1, 2}, indexes)
	assert.Equal(t, externalapi.EventBatchStatusFailed, ok.Results[0].Status)
	stale, reserved := ok.Results[0].Error.Or(""), ok.Results[1].Error.Or("")
	assert.Contains(t, stale, "backfill")
	assert.Equal(t, externalapi.EventBatchStatusFailed, ok.Results[1].Status)
	assert.Contains(t, reserved, "reserved")
	assert.Equal(t, externalapi.EventBatchStatusAccepted, ok.Results[2].Status)
}

// An API client cannot record one of the system's SMS actions.
func TestExternalEventsRefuseSMSActions(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))

	err := env.ExternalScoped(t, apitokens.ScopeEventsWrite).EventsCreate(t.Context(), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{SubjectId: "s-1", Action: systemevent.SmsDelivered}},
	})
	refused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Or(""), "reserved")
}
