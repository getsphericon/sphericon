package unsubscriberecording_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// A click that a concurrent one beat to the opt-out finds it written when its insert goes ahead
// (ON CONFLICT DO NOTHING): it succeeds and records nothing more, no second email.unsubscribed.
func TestAClickThatLosesTheRaceToTheOptOutRecordsNothingMore(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	scope := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	dest := fixtures.ContactAliceEmail

	release := env.HoldOpen(t, events.Ingest(scope), firstOptOut(ctx, dest))

	errs := env.QueueBehind(t, release,
		testhelper.Writer{Name: "second click", Run: func() error {
			return testhelper.Module[*unsubscriberecording.UseCase](env).RecordLink(ctx, scope, linktarget.Unsubscribe{
				WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Channel: channels.Email,
				Destination: dest, Source: sendingsource.Everything(),
			})
		}})

	require.NoError(t, errs["second click"])
	client := env.Unscoped
	optOut, err := client.Unsubscribe.Query().Where(
		unsubscribe.WorkspaceID(fixtures.AcmeID), unsubscribe.DestinationEQ(dest),
		unsubscribes.FromSource(sendingsource.Everything()),
	).Only(ctx)
	require.NoError(t, err, "one opt-out")
	assert.Equal(t, channels.Email, optOut.Channel)
	logged, err := client.Event.Query().Where(
		event.WorkspaceID(fixtures.AcmeID), event.Action(systemevent.EmailUnsubscribed), event.Email(emailaddress.Address(dest)),
	).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, logged, "the click that found the opt-out written publishes nothing")
}

// firstOptOut is the write of the click that wins the race: the opt-out of dest from everything,
// which fails when it was written already, since the race needs this click to write it.
func firstOptOut(ctx context.Context, dest string) func(ts *ent.Scoped, _ events.Publisher) error {
	return func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the first opt-out is the write the racing opt-out under test is compared with
		added, err := unsubscribes.New(nil).Add(ctx, ts, unsubscribes.OptOut{
			Channel: channels.Email, Destination: dest, Source: sendingsource.Everything(),
			Via: unsubscribevia.Link, At: consentorder.At(time.Now()),
		})
		if err == nil && added.ID == 0 {
			return errors.New("the first click found the opt-out already written")
		}
		return err
	}
}
