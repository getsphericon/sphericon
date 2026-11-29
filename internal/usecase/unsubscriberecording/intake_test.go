package unsubscriberecording_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
)

func TestUnsubscribeValidatesTheSourceAndIsIdempotent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	_, err := testhelper.Module[*unsubscriberecording.UseCase](env).Unsubscribe(ctx, s, "  ", eligibility.SourceBroadcasts)
	require.ErrorIs(t, err, unsubscribes.ErrDestinationEmpty)
	_, err = testhelper.Module[*unsubscriberecording.UseCase](env).Unsubscribe(ctx, s, fixtures.ContactAliceEmail, "newsletter")
	require.ErrorIs(t, err, unsubscriberecording.ErrInvalidSource)
	_, err = testhelper.Module[*unsubscriberecording.UseCase](env).Unsubscribe(ctx, s, fixtures.ContactAliceEmail, "automation:999999")
	require.ErrorIs(t, err, unsubscriberecording.ErrUnknownAutomation)

	first, err := testhelper.Module[*unsubscriberecording.UseCase](env).Unsubscribe(ctx, s, "Alice@Example.com", eligibility.SourceBroadcasts)
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactAliceEmail, first.Destination)
	assert.Equal(t, eligibility.SourceBroadcasts, first.SendingSource)

	again, err := testhelper.Module[*unsubscriberecording.UseCase](env).Unsubscribe(ctx, s, fixtures.ContactAliceEmail, eligibility.SourceBroadcasts)
	require.NoError(t, err)
	assert.Equal(t, first.ID, again.ID, "a repeat is a no-op")
}

func TestUnsubscribeAcceptsAnAutomationOfTheWorkspaceOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	source := "automation:" + strconv.Itoa(fixtures.AutomationWelcomeSeriesID)

	got, err := testhelper.Module[*unsubscriberecording.UseCase](env).Unsubscribe(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.ContactAliceEmail, source)
	require.NoError(t, err)
	assert.Equal(t, source, got.SendingSource)

	_, err = testhelper.Module[*unsubscriberecording.UseCase](env).Unsubscribe(ctx, env.DB.Scoped(fixtures.GlobexID), fixtures.ContactAliceEmail, source)
	assert.ErrorIs(t, err, unsubscriberecording.ErrUnknownAutomation, "another Workspace's Automation is unknown")
}

// An opt-out the API records is `manual` and of now.
func TestAnOptOutByHandIsRecordedManual(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)

	_, err := testhelper.Module[*unsubscriberecording.UseCase](env).OptOut(t.Context(), acme, unsubscriberecording.OptOutInput{
		Channel: channels.Email, Destination: "by-hand@example.com",
	})
	require.NoError(t, err)
	unsubscribed := testhelper.Queued[*events.EmailEngagement](t, env, systemevent.EmailUnsubscribed)

	require.Len(t, unsubscribed, 1)
	assert.Equal(t, events.UnsubscribedByManual, unsubscribed[0].Via)
	assert.Equal(t, "by-hand@example.com", unsubscribed[0].Email)
}

// An opt-out by hand of an Automation's source names that Automation on email.unsubscribed, as the
// link's does.
func TestAnOptOutByHandOfAnAutomationNamesIt(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := testhelper.Module[*unsubscriberecording.UseCase](env).Unsubscribe(t.Context(), env.DB.Scoped(fixtures.AcmeID),
		fixtures.ContactAliceEmail, eligibility.AutomationSource(fixtures.AutomationWelcomeSeriesID))
	require.NoError(t, err)
	unsubscribed := testhelper.Queued[*events.EmailEngagement](t, env, systemevent.EmailUnsubscribed)

	require.Len(t, unsubscribed, 1)
	assert.Equal(t, int64(fixtures.AutomationWelcomeSeriesID), unsubscribed[0].AutomationID)
	assert.Equal(t, int64(fixtures.ContactAliceID), unsubscribed[0].ContactID)
}
