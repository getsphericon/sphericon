package unsubscriberecording_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestUnsubscribeValidatesTheSourceAndIsIdempotent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)

	_, err := testhelper.Module[*unsubscriberecording.Hand](env).OptOut(ctx, s, unsubscriberecording.OptOutInput{
		Channel: channels.Email, Destination: "  ", Source: sendingsource.Broadcasts(),
	})
	require.ErrorIs(t, err, unsubscribes.ErrDestinationEmpty)
	_, err = testhelper.Module[*unsubscriberecording.Hand](env).OptOut(ctx, s, unsubscriberecording.OptOutInput{
		Channel: channels.Email, Destination: fixtures.ContactAliceEmail, Source: sendingsource.Source{},
	})
	require.ErrorIs(t, err, validation.ErrSendingSourceInvalid)
	_, err = testhelper.Module[*unsubscriberecording.Hand](env).OptOut(ctx, s, unsubscriberecording.OptOutInput{
		Channel: channels.Email, Destination: fixtures.ContactAliceEmail, Source: sendingsource.Automation(999999),
	})
	require.ErrorIs(t, err, unsubscriberecording.ErrUnknownAutomation)

	first, err := testhelper.Module[*unsubscriberecording.Hand](env).OptOut(ctx, s, unsubscriberecording.OptOutInput{
		Channel: channels.Email, Destination: "Alice@Example.com", Source: sendingsource.Broadcasts(),
	})
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactAliceEmail, first.Destination)
	assert.Equal(t, sendingsource.KindBroadcasts, first.SendingSource)
	assert.Nil(t, first.AutomationID)

	again, err := testhelper.Module[*unsubscriberecording.Hand](env).OptOut(ctx, s, unsubscriberecording.OptOutInput{
		Channel: channels.Email, Destination: fixtures.ContactAliceEmail, Source: sendingsource.Broadcasts(),
	})
	require.NoError(t, err)
	assert.Equal(t, first.ID, again.ID, "a repeat is a no-op")
}

func TestUnsubscribeAcceptsAnAutomationOfTheWorkspaceOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	source := sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)

	got, err := testhelper.Module[*unsubscriberecording.Hand](env).OptOut(ctx, scoped.New(env.DB, fixtures.AcmeID), unsubscriberecording.OptOutInput{
		Channel: channels.Email, Destination: fixtures.ContactAliceEmail, Source: source,
	})
	require.NoError(t, err)
	gotSource, err := unsubscribes.SourceOf(got)
	require.NoError(t, err)
	assert.Equal(t, source, gotSource)

	_, err = testhelper.Module[*unsubscriberecording.Hand](env).OptOut(ctx, scoped.New(env.DB, fixtures.GlobexID), unsubscriberecording.OptOutInput{
		Channel: channels.Email, Destination: fixtures.ContactAliceEmail, Source: source,
	})
	assert.ErrorIs(t, err, unsubscriberecording.ErrUnknownAutomation, "another Workspace's Automation is unknown")
}

// An opt-out the API records is `manual` and of now.
func TestAnOptOutByHandIsRecordedManual(t *testing.T) {
	at := time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	acme := scoped.New(env.DB, fixtures.AcmeID)

	_, err := testhelper.Module[*unsubscriberecording.Hand](env).OptOut(t.Context(), acme, unsubscriberecording.OptOutInput{
		Channel: channels.Email, Destination: "by-hand@example.com", Source: sendingsource.Broadcasts(),
	})
	require.NoError(t, err)
	unsubscribed := testhelper.Queued[*contactevents.EmailUnsubscribed](t, env, systemevent.EmailUnsubscribed)

	emails := lo.Map(unsubscribed, func(e *contactevents.EmailUnsubscribed, _ int) string { return e.Email })
	require.Equal(t, []string{"by-hand@example.com"}, emails)
	assert.Equal(t, events.UnsubscribedByManual, unsubscribed[0].Via)
	assert.Equal(t, at, unsubscribed[0].ObservedAt)
}

// An opt-out by hand of an Automation's source names that Automation on email.unsubscribed, as the
// link's does.
func TestAnOptOutByHandOfAnAutomationNamesIt(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := testhelper.Module[*unsubscriberecording.Hand](env).OptOut(t.Context(), scoped.New(env.DB, fixtures.AcmeID), unsubscriberecording.OptOutInput{
		Channel: channels.Email, Destination: fixtures.ContactAliceEmail, Source: sendingsource.Automation(fixtures.AutomationWelcomeSeriesID),
	})
	require.NoError(t, err)
	unsubscribed := testhelper.Queued[*contactevents.EmailUnsubscribed](t, env, systemevent.EmailUnsubscribed)

	contactIDs := lo.Map(unsubscribed, func(e *contactevents.EmailUnsubscribed, _ int) int64 { return e.ContactID })
	require.Equal(t, []int64{fixtures.ContactAliceID}, contactIDs)
	assert.Equal(t, int64(fixtures.AutomationWelcomeSeriesID), unsubscribed[0].AutomationID)
}
