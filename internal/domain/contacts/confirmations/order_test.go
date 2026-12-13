package confirmations_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
)

// Consent given before the number last withdrew it changes nothing (ADR 0154): the caller is told,
// and the number stays unconfirmed.
func TestAConfirmationOlderThanTheWithdrawalIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	number := fixtures.ContactTexterPhone
	stopped := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	require.NoError(t, env.Bus.Publish(t.Context(), &events.SmsStopObserved{
		WorkspaceID: fixtures.AcmeID, Phone: number, Via: events.UnsubscribedByKeyword, DedupID: "stop", ObservedAt: stopped,
	}))

	given := confirmations.New(env.Bus, unsubscribes.New(), func() time.Time { return stopped.Add(-time.Hour) })
	_, err := given.Confirm(t.Context(), env.DB.Scoped(fixtures.AcmeID), confirmations.ConfirmInput{
		Channel: channels.SMS, Destination: number, Evidence: evidence,
	})

	consent, readErr := given.ReadContactSMS(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.ContactTexterID)
	require.NoError(t, readErr)
	require.ErrorIs(t, err, confirmations.ErrSuperseded)
	assert.Nil(t, consent.Confirmation)
}

// A double opt-in link followed before the address left everything changes nothing, and is in the
// Contact's history as such.
func TestALateDoubleOptInIsRecordedAsChangingNothing(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	left := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	// test writes: the opt-out is the earlier step: the late double opt-in under test must change nothing after it
	_, err := unsubscriberecording.New(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*automations.Module](env), testhelper.Module[*unsubscribes.Module](env),
		testhelper.Module[*channelstop.Module](env), testhelper.Module[*contactconsent.Module](env), func() time.Time { return left }).
		Unsubscribe(t.Context(), s, fixtures.ContactAliceEmail, sendingsource.Everything())
	require.NoError(t, err)

	followed := confirmations.New(env.Bus, unsubscribes.New(), func() time.Time { return left.Add(-time.Minute) })
	err = followed.RecordConfirmation(t.Context(), s, linktarget.Confirmation{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Destination: fixtures.ContactAliceEmail,
	}, "")

	require.NoError(t, err)
	history := env.Unscoped.Event.Query().Where(
		event.ContactID(fixtures.ContactAliceID), event.Action(systemevent.ContactConsentSuperseded),
	).AllX(t.Context())
	confirmed := s.Confirmation().Query().Where(confirmation.DestinationEQ(fixtures.ContactAliceEmail)).ExistX(t.Context())
	assert.False(t, confirmed)
	observations := lo.Map(history, func(e *ent.Event, _ int) map[string]any { return e.Properties })
	require.Equal(t, []map[string]any{{"channel": "email", "observation": "start"}}, observations)
	assert.Equal(t, left.Add(-time.Minute), history[0].OccurredAt.UTC())
}
