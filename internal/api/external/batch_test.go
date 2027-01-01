package external_test

import (
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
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
			{Email: externalapi.NewOptNilEmailAddress("batch-new@example.com"), FirstName: externalapi.NewOptNilContactName("New")},
			{Email: externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail)},
			{FirstName: externalapi.NewOptNilContactName("Nobody")}, // no alias key
			{SubjectID: externalapi.NewOptNilString("batch-subject-1")},
		},
	}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	indexes := lo.Map(ok.Results, func(r externalapi.ContactBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0, 1, 2, 3}, indexes)

	assert.Equal(t, externalapi.ContactBatchStatusCreated, ok.Results[0].Status)
	assert.True(t, ok.Results[0].ContactID.IsSet())
	assert.Equal(t, externalapi.ContactBatchStatusUpdated, ok.Results[1].Status)
	id, _ := ok.Results[1].ContactID.Get()
	assert.Equal(t, entityIDString(fixtures.ContactAliceID), id)
	assert.Equal(t, externalapi.ContactBatchStatusFailed, ok.Results[2].Status)
	assert.NotEmpty(t, ok.Results[2].Error.Value.Detail.Or(""))
	assert.False(t, ok.Results[2].ContactID.IsSet())
	assert.Equal(t, externalapi.ContactBatchStatusCreated, ok.Results[3].Status)

	created := env.QueuedOne(t, systemevent.ContactCreated, map[string]any{"email": "batch-new@example.com"})
	newID, _ := ok.Results[0].ContactID.Get()
	assert.Equal(t, strconv.FormatInt(testhelper.Key(newID), 10), fmt.Sprint(created.Data["contactId"]))
	aliceCreated := env.QueuedMatching(t, systemevent.ContactCreated, map[string]any{"email": fixtures.ContactAliceEmail})
	assert.Empty(t, aliceCreated)
}

// The address check of the intake (ADR 0117): a new address at a domain without mail fails with
// its reason, a disposable or role address is stored with its warnings.
func TestExternalContactsBatchUpsertChecksAddresses(t *testing.T) {
	r := dnstest.Resolver(t, map[string]mockdns.Zone{
		"mx.test.":        {MX: []net.MX{{Host: "mail.mx.test.", Pref: 10}}},
		"mailinator.com.": {MX: []net.MX{{Host: "mail.mailinator.com.", Pref: 10}}},
		"gmial.com.":      {MX: []net.MX{{Host: "mail.gmial.com.", Pref: 10}}},
	})
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock), testhelper.WithMailResolver(r))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	ok, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
		Contacts: []externalapi.UpsertContactInput{
			{Email: externalapi.NewOptNilEmailAddress("ann@missing.test")},
			{Email: externalapi.NewOptNilEmailAddress("sales@mailinator.com")},
			{Email: externalapi.NewOptNilEmailAddress("bob@mx.test")},
			{Email: externalapi.NewOptNilEmailAddress("jane@gmial.com")},
		},
	}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	indexes := lo.Map(ok.Results, func(r externalapi.ContactBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0, 1, 2, 3}, indexes)

	assert.Equal(t, externalapi.ContactBatchStatusFailed, ok.Results[0].Status)
	assert.Equal(t, "the domain of this email address does not accept mail; check the address for a typo or use another one", ok.Results[0].Error.Value.Detail.Or(""))
	assert.Empty(t, ok.Results[0].Warnings)
	assert.Equal(t, externalapi.ContactBatchStatusCreated, ok.Results[1].Status)
	assert.Equal(t, []externalapi.ContactBatchWarning{
		externalapi.ContactBatchWarningDisposableEmail, externalapi.ContactBatchWarningRoleEmail,
		externalapi.ContactBatchWarningEmailNotVerified,
	}, ok.Results[1].Warnings)
	assert.Equal(t, externalapi.ContactBatchStatusCreated, ok.Results[2].Status)
	assert.Equal(t, []externalapi.ContactBatchWarning{externalapi.ContactBatchWarningEmailNotVerified}, ok.Results[2].Warnings)
	assert.True(t, ok.Results[2].SuggestedEmail.Null)
	assert.Equal(t, externalapi.ContactBatchStatusCreated, ok.Results[3].Status)
	assert.Equal(t, []externalapi.ContactBatchWarning{
		externalapi.ContactBatchWarningDisposableEmail, externalapi.ContactBatchWarningEmailTypo,
		externalapi.ContactBatchWarningEmailNotVerified,
	}, ok.Results[3].Warnings, "gmial.com is on the disposable list as well")
	assert.Equal(t, externalapi.NewNilEmailAddress("jane@gmail.com"), ok.Results[3].SuggestedEmail)
}

// More than 1000 items is rejected as a whole.
func TestAContactsBatchOverItsLimitIsRefusedWhole(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	tooMany := make([]externalapi.UpsertContactInput, 1001)
	for i := range tooMany {
		tooMany[i] = externalapi.UpsertContactInput{SubjectID: externalapi.NewOptNilString("limit")}
	}

	_, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: tooMany}, externalapi.ContactsBatchUpsertParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	written, err := env.Unscoped.Contact.Query().Where(contact.SubjectID("limit")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, written)
}

func TestAReadTokenUpsertsNoContactBatch(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.ContactsBatchUpsert(t.Context(), subjectContacts("read-only"), externalapi.ContactsBatchUpsertParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	written, err := env.Unscoped.Contact.Query().Where(contact.SubjectID("read-only")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, written)
}

func TestExternalEventsCreateMixedItems(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	ok, err := c.EventsCreate(t.Context(), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{
			{SubjectID: externalapi.NewOptNilString("user:" + fixtures.ContactAliceEmail), Action: "batch_a"},
			{SubjectID: externalapi.NewOptNilString("user:" + fixtures.ContactAliceEmail), Action: "  "}, // blank action
			{SubjectID: externalapi.NewOptNilString(""), Action: "batch_c"},                              // blank subject
			{SubjectID: externalapi.NewOptNilString("user:" + fixtures.ContactBobEmail), Action: "batch_d"},
		},
	}, externalapi.EventsCreateParams{})
	require.NoError(t, err)
	indexes := lo.Map(ok.Results, func(r externalapi.EventResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0, 1, 2, 3}, indexes)

	want := []externalapi.EventResultStatus{
		externalapi.EventResultStatusAccepted, externalapi.EventResultStatusFailed,
		externalapi.EventResultStatusFailed, externalapi.EventResultStatusAccepted,
	}
	statuses := lo.Map(ok.Results, func(r externalapi.EventResult, _ int) externalapi.EventResultStatus { return r.Status })
	assert.Equal(t, want, statuses)
	failed := lo.Filter(ok.Results, func(r externalapi.EventResult, _ int) bool {
		return r.Status == externalapi.EventResultStatusFailed
	})
	failedIndexes := lo.Map(failed, func(r externalapi.EventResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{1, 2}, failedIndexes)
	for _, r := range failed {
		problem := r.Error.Value
		assert.False(t, r.Error.Null, "a failed Event carries its error")
		assert.Equal(t, externalapi.ProblemCodeInvalidRequest, problem.Code)
		assert.Equal(t, int32(http.StatusBadRequest), problem.Status.Or(0))
		assert.NotEmpty(t, problem.Detail.Or(""))
	}
	accepted := lo.Filter(ok.Results, func(r externalapi.EventResult, _ int) bool {
		return r.Status == externalapi.EventResultStatusAccepted
	})
	assert.Equal(t, []bool{true, true}, lo.Map(accepted, func(r externalapi.EventResult, _ int) bool { return r.Error.Null }), "an accepted Event has no error")

	actions := lo.Map(queuedCollected(t, env), func(r collectedRow, _ int) string { return r.event.Action })
	assert.ElementsMatch(t, []string{"batch_a", "batch_d"}, actions, "only the valid items were published")
}

// A backfilled batch is accepted per item and stored as history, which no consumer is handed; a
// client event id rides along as the Event's source id.
func TestExternalEventsBackfill(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	ok, err := c.EventsCreate(t.Context(), &externalapi.RecordEventsInput{
		Backfill: externalapi.NewOptBool(true),
		Events: []externalapi.EventInput{
			{
				SubjectID: externalapi.NewOptNilString("s-1"), Action: "order_paid", ClientEventID: externalapi.NewOptNilClientEventID("order-1"),
				OccurredAt: externalapi.NewOptNilTimestamp(externalapi.Timestamp(eventsNow.AddDate(-2, 0, 0))),
			},
		},
	}, externalapi.EventsCreateParams{})
	require.NoError(t, err)
	statuses := lo.Map(ok.Results, func(r externalapi.EventResult, _ int) externalapi.EventResultStatus { return r.Status })
	assert.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted}, statuses)

	dedupID := events.DedupKey(events.SourceAPI, fixtures.AcmeID, "order-1")
	stored := env.StoredEvents(t, "order_paid")
	sourceIDs := lo.Map(stored, func(e *ent.Event, _ int) string { return lo.FromPtr(e.SourceID) })
	require.Equal(t, []string{events.NameCollected + ":" + dedupID}, sourceIDs)
	assert.True(t, events.WasHistory(stored[0]))
	queued := env.QueuedEnvelopes(t, events.NameCollected)
	assert.Empty(t, queued, "history reaches no consumer")
}

// A backfilled Contact is written with its Tags and consent, and every Event it records is history,
// which no consumer is handed; the batch's Audit entry is not history and is.
func TestExternalContactsBackfill(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	const address = "moved@example.com"

	ok, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
		Backfill: externalapi.NewOptBool(true),
		Contacts: []externalapi.UpsertContactInput{{
			Email: externalapi.NewOptNilEmailAddress(address),
			Tags:  []string{"moved"},
			EmailConsent: externalapi.NewOptImportedConsentEvidence(externalapi.ImportedConsentEvidence{
				Wording: "Send me news", Source: "Sign-up page", Brand: "Acme",
			}),
		}},
	}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
	statuses := lo.Map(ok.Results, func(r externalapi.ContactBatchItemResult, _ int) externalapi.ContactBatchStatus { return r.Status })
	require.Equal(t, []externalapi.ContactBatchStatus{externalapi.ContactBatchStatusCreated}, statuses)

	created := testhelper.Key(ok.Results[0].ContactID.Value)
	for _, action := range []string{systemevent.ContactCreated, systemevent.ContactTagged, systemevent.EmailConfirmed} {
		stored := lo.Filter(env.StoredEvents(t, action), func(e *ent.Event, _ int) bool { return lo.FromPtr(e.ContactID) == created })
		history := lo.Map(stored, func(e *ent.Event, _ int) bool { return events.WasHistory(e) })
		assert.Equal(t, []bool{true}, history, action)
		queued := env.QueuedEnvelopes(t, action)
		assert.Empty(t, queued, "history reaches no consumer: %s", action)
	}
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	audited := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	assert.Equal(t, []auditaction.Action{auditaction.ContactImport}, audited)
}

// The live path refuses history: an old Event sent alone is refused, with the way to send it.
func TestAnOldEventOnTheLivePathIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	old := externalapi.NewOptNilTimestamp(externalapi.Timestamp(eventsNow.AddDate(-2, 0, 0)))

	// test writes: recording the Event is the operation under test: its refusal is asserted
	err := testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{SubjectID: externalapi.NewOptNilString("s-1"), Action: "order_paid", OccurredAt: old}},
	})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "backfill")
	published := queuedCollected(t, env)
	assert.Empty(t, published, "nothing is recorded")
}

// The live path refuses history and the system's own actions, and the answer reports each refusal
// per Event, as a problem.
func TestExternalEventsRefuseHistoryAndReservedActionsOnTheLivePath(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	old := externalapi.NewOptNilTimestamp(externalapi.Timestamp(eventsNow.AddDate(-2, 0, 0)))

	ok, err := c.EventsCreate(t.Context(), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{
			{SubjectID: externalapi.NewOptNilString("s-1"), Action: "order_paid", OccurredAt: old},
			{SubjectID: externalapi.NewOptNilString("s-1"), Action: systemevent.EmailOpened},
			{SubjectID: externalapi.NewOptNilString("s-1"), Action: "order_paid"},
		},
	}, externalapi.EventsCreateParams{})

	require.NoError(t, err)
	indexes := lo.Map(ok.Results, func(r externalapi.EventResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0, 1, 2}, indexes)
	assert.Equal(t, externalapi.EventResultStatusFailed, ok.Results[0].Status)
	stale, reserved := ok.Results[0].Error.Value.Detail.Or(""), ok.Results[1].Error.Value.Detail.Or("")
	assert.Contains(t, stale, "backfill")
	assert.Equal(t, externalapi.EventResultStatusFailed, ok.Results[1].Status)
	assert.Contains(t, reserved, "reserved")
	assert.Equal(t, externalapi.EventResultStatusAccepted, ok.Results[2].Status)
}

func TestExternalEventsRejectReservedNamespacesInLiveAndHistoricalIntake(t *testing.T) {
	for name, backfill := range map[string]bool{"live": false, "history": true} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
			c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
			occurredAt := externalapi.NewOptNilTimestamp(externalapi.Timestamp(eventsNow))
			event := func(action, id string) externalapi.EventInput {
				return externalapi.EventInput{
					SubjectID: externalapi.NewOptNilString("s-1"), Action: action, OccurredAt: occurredAt,
					ClientEventID: externalapi.NewOptNilClientEventID(externalapi.ClientEventID(id)),
				}
			}

			result, err := c.EventsCreate(t.Context(), &externalapi.RecordEventsInput{
				Backfill: externalapi.NewOptBool(backfill),
				Events: []externalapi.EventInput{
					event("  MeSSage.unknown  ", "message"), event("AuDiT.entry", "audit"), event(" Suppression.future ", "suppression"),
					event("unseen.customer_action", "unseen"), event("page_view", "view"),
				},
			}, externalapi.EventsCreateParams{})

			require.NoError(t, err)
			statuses := eventStatuses(result)
			require.Equal(t, []externalapi.EventResultStatus{
				externalapi.EventResultStatusFailed, externalapi.EventResultStatusFailed, externalapi.EventResultStatusFailed,
				externalapi.EventResultStatusAccepted, externalapi.EventResultStatusAccepted,
			}, statuses)
			details := lo.Map(result.Results[:3], func(r externalapi.EventResult, _ int) bool {
				return strings.Contains(r.Error.Value.Detail.Or(""), "reserved")
			})
			assert.Equal(t, []bool{true, true, true}, details)
		})
	}
}

// An API client cannot record one of the system's SMS actions.
func TestExternalEventsRefuseSMSActions(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(eventsClock))
	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)

	// test writes: recording the Event is the operation under test: its refusal is asserted
	err := testhelper.RecordEvents(t.Context(), c, &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{SubjectID: externalapi.NewOptNilString("s-1"), Action: systemevent.MessageDelivered}},
	})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "reserved")
	published := queuedCollected(t, env)
	assert.Empty(t, published, "nothing is recorded")
}

// A failed item of a Contacts batch carries its error shaped like the problem the item alone would
// have been answered with, as an Event's does, so one error handler reads both (ADR 0222): its
// pointers are into the request body, and a succeeded item has no error.
func TestAFailedContactItemCarriesAProblemPointingIntoTheRequest(t *testing.T) {
	env := testhelper.Setup(t)
	out, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
		Contacts: []externalapi.UpsertContactInput{
			{SubjectID: externalapi.NewOptNilString("problem-shaped-ok")},
			{FirstName: externalapi.NewOptNilContactName("Nobody")}, // no alias key
		},
	}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	assert.True(t, out.Results[0].Error.Null, "a succeeded item has no error")
	failed := out.Results[1].Error
	require.False(t, failed.Null)
	assert.Equal(t, externalapi.ProblemCodeInvalidRequest, failed.Value.Code)
	assert.Equal(t, int32(http.StatusBadRequest), failed.Value.Status.Or(0))
	assert.NotEmpty(t, failed.Value.Detail.Or(""))
	for _, e := range failed.Value.Errors {
		assert.True(t, strings.HasPrefix(e.Pointer, "/contacts/1"), e.Pointer)
	}
}
