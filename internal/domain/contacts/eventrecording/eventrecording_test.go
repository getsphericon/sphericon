package eventrecording_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixtures: workspace acme (1) has events page_view and purchase; contact 1 is
// alice@example.com. Assertions read what Record published, decoded.

func queuedCollected(t *testing.T, env *testhelper.TestEnv) []*events.CollectedEvent {
	t.Helper()
	return testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
}

// collectedSubjects are the subject ids of the collected Events, in the order they were published.
func collectedSubjects(got []*events.CollectedEvent) []string {
	return lo.Map(got, func(e *events.CollectedEvent, _ int) string { return e.SubjectID })
}

func TestRecordAttachesEventToExistingContactByAlias(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)

	err := m.Record(t.Context(), scoped.New(env.DB, fixtures.AcmeID), []eventrecording.Input{
		{SubjectID: "s-1", Action: "page_view", Email: new("ALICE@example.com")},
		{SubjectID: "nobody", Action: "signup", Email: new("nobody@example.com"), Backfill: true, OccurredAt: testNow.Add(-time.Hour)},
		{Action: "page_view", Email: new("alice@example.com")},
	})
	require.NoError(t, err)

	got := queuedCollected(t, env)
	subjects := collectedSubjects(got)
	require.Equal(t, []string{"s-1", ""}, subjects, "history is handed to no consumer")
	assert.Equal(t, int64(fixtures.ContactAliceID), got[0].ContactID, "email alias resolves to the existing contact")
	assert.Equal(t, int64(fixtures.ContactAliceID), got[1].ContactID, "the email is enough")
	assert.Equal(t, int64(fixtures.AcmeID), got[0].WorkspaceID)
	assert.Equal(t, "page_view", got[0].Action)
}

func TestRecordCarriesPropertiesVerbatim(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)

	require.NoError(t, m.Record(t.Context(), scoped.New(env.DB, fixtures.AcmeID), []eventrecording.Input{
		{SubjectID: "s", Action: "added_to_cart", Properties: map[string]any{"sku": "A1"}},
	}))

	got := queuedCollected(t, env)
	subjects := collectedSubjects(got)
	require.Equal(t, []string{"s"}, subjects)
	assert.Equal(t, "A1", got[0].Properties["sku"])
}

// liveWindow is the test instance's live window, the production default; testNow is its clock.
const liveWindow = 72 * time.Hour

var testNow = time.Date(2026, 10, 19, 12, 0, 0, 0, time.UTC)

func newModule(env *testhelper.TestEnv) *eventrecording.Module {
	return eventrecording.New(env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*orders.Module](env), testhelper.Module[*visitors.Module](env), eventrecording.LivePolicy{Window: liveWindow, Now: func() time.Time { return testNow }})
}
