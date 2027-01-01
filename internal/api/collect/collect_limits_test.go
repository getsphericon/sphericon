package collect_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func eventBatch(n int) *collectapi.CollectEventsInput {
	f := gofakeit.New(1)
	batch := make([]collectapi.CollectEventInput, n)
	for i := range batch {
		batch[i] = fakeCollectEvent(f)
	}
	return fakeCollectEventsForm(batch...)
}

func TestCollectAcceptsABatchOf100Events(t *testing.T) {
	env := testhelper.Setup(t)
	form := eventBatch(100)

	// test writes: collecting a batch at the limit is the operation under test: it is asserted to be accepted
	_, err := env.CollectAcme(t).CollectEventsCreate(t.Context(), form)

	require.NoError(t, err)
	published := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	sent := lo.Map(form.Events, func(e collectapi.CollectEventInput, _ int) string { return e.VisitorID })
	collected := lo.Map(published, func(e *events.CollectedEvent, _ int) string { return e.VisitorID })
	assert.ElementsMatch(t, sent, collected)
}

// ogen validates the decoded body and answers the contract's 400 before a handler runs.
func TestCollectRefusesABatchOver100Events(t *testing.T) {
	env := testhelper.Setup(t)
	form := eventBatch(101)

	// test writes: collecting a batch over the limit is the operation under test: its refusal is asserted
	_, err := env.CollectAcme(t).CollectEventsCreate(t.Context(), form)

	testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	published := env.QueuedEnvelopes(t)
	assert.Empty(t, published)
}

func TestCollectAcceptsAnEventWhoseFieldsAreAtTheirLimits(t *testing.T) {
	env := testhelper.Setup(t)
	tracked := fakeCollectEvent(gofakeit.New(1))
	tracked.VisitorID = strings.Repeat("v", 255)
	tracked.Action = strings.Repeat("a", 255)
	form := fakeCollectEventsForm(tracked)

	// test writes: collecting an Event at the limits is the operation under test
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), form)

	require.NoError(t, err)
	published := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	collected := lo.Map(published, func(e *events.CollectedEvent, _ int) string { return e.VisitorID })
	assert.Equal(t, []string{tracked.VisitorID}, collected)
}

func TestCollectAcceptsAnIdentifyWhoseFieldsAreAtTheirLimits(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.VisitorID = strings.Repeat("v", 255)
	// 32 characters: a valid number, its digits spaced out.
	form.Phone = collectapi.NewOptNilIdentifyPhone(collectapi.IdentifyPhone("+1" + strings.Repeat(" ", 18) + "415 555 0118"))
	form.SubjectID = collectapi.NewOptNilIdentifySubjectID(collectapi.IdentifySubjectID(strings.Repeat("s", 255)))

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	created, err := env.Unscoped.Contact.Query().
		Where(contact.WorkspaceID(fixtures.AcmeID), contact.SubjectID(strings.Repeat("s", 255))).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, new("+14155550118"), created.Phone)
}
