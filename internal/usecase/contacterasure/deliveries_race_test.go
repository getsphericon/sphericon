package contacterasure_test

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventintake"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// eraseWhileRecording processes the delivery up to the first event of Unheld that wants matches, which
// it leaves uncommitted, starts the Erasure of id, and lets the processing go on once the Erasure waits
// for it. It returns the error of each.
func eraseWhileRecording(t *testing.T, env *testhelper.TestEnv, deliveryID int64, wants func(events.DomainEvent) bool, id contacterasure.Identifier) (processed, erased error) {
	t.Helper()
	recording, release := make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(unblock)
	var first sync.Once
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(envelope events.Envelope, ev events.DomainEvent) bool {
			return envelope.WorkspaceID == fixtures.UnheldID && wants(ev)
		},
		Handle: func(context.Context, *ent.Scoped, events.Publisher, events.Envelope, events.DomainEvent) error {
			first.Do(func() { close(recording); <-release })
			return nil
		},
	})
	intake := testhelper.Module[*businesseventintake.Module](env)
	scope := events.Ingest(env.DB.Scoped(fixtures.UnheldID))
	done := make(chan error, 1)
	go func() {
		// test writes: the recording the Erasure meets is half of the race under test.
		done <- intake.ProcessEvent(t.Context(), scope, deliveryID, jobrun.Attempt{Number: 1, Limit: 5}).Err
	}()
	testhelper.Receive(t, recording, "the operation is recorded and not committed")
	errs := env.QueueBehind(t, unblock, testhelper.Writer{Name: "erasure", Run: func() error {
		return erase(t, env, fixtures.UnheldID, id)
	}})
	return testhelper.Receive(t, done, "the delivery is processed"), errs["erasure"]
}

// The Contact a delivery's Identify is making when the Erasure of its address starts goes with it.
func TestAnErasureTakesTheContactADeliveryIsMaking(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())

	processed, erased := eraseWhileRecording(t, env, fixtures.BusinessEventDeliveryUnheldIdentifyID, func(ev events.DomainEvent) bool {
		_, created := ev.(*contactevents.ContactCreated)
		return created
	}, contacterasure.Identifier{Address: new(unheldAddress)})

	require.NoError(t, processed)
	require.NoError(t, erased)
	left, err := env.DB.Scoped(fixtures.UnheldID).Contact().Query().
		Where(contact.Or(contact.Email(unheldAddress), contact.SubjectID("guest-7"))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, left)
	row, _ := keptDelivery(t, env, fixtures.BusinessEventDeliveryUnheldIdentifyID)
	assert.Equal(t, businesseventprocessing.Applied, row.ProcessingState)
}

// An Erasure of the Contact whose Track is being recorded waits for the delivery before it takes the
// Contact, so neither is the victim of a deadlock.
func TestAnErasureWaitsForTheDeliveryThatTracksItsContact(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())

	processed, erased := eraseWhileRecording(t, env, fixtures.BusinessEventDeliveryUnheldMonaID, func(ev events.DomainEvent) bool {
		_, collected := ev.(*events.CollectedEvent)
		return collected
	}, contacterasure.Identifier{ContactID: fixtures.ContactUnheldMonaID})

	require.NoError(t, processed)
	require.NoError(t, erased)
	left, err := env.DB.Scoped(fixtures.UnheldID).Contact().Query().Where(contact.SubjectID("mona-1")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, left)
}
