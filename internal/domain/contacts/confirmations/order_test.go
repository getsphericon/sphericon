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
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestOnlyStoreEmailSubscriptionsCanOmitWordingAndBrand(t *testing.T) {
	env := testhelper.Setup(t)
	given := testhelper.Module[*confirmations.Module](env)
	scope := scoped.New(env.DB, fixtures.AcmeID)
	_, err := given.Confirm(t.Context(), scope, confirmations.ConfirmInput{
		Channel: channels.Email, Destination: fixtures.ContactExportSubjectEmail, Evidence: confirmations.Evidence{Source: "checkout"},
	})
	require.ErrorIs(t, err, confirmations.ErrWordingEmpty)
	_, err = given.Confirm(t.Context(), scope, confirmations.ConfirmInput{
		Channel: channels.SMS, Destination: fixtures.ContactTexterPhone, Evidence: confirmations.StoreEmailSubscription("store"),
	})
	require.ErrorIs(t, err, confirmations.ErrWordingEmpty)
	_, err = given.Confirm(t.Context(), scope, confirmations.ConfirmInput{
		Channel: channels.Email, Destination: fixtures.ContactExportSubjectEmail, Evidence: confirmations.StoreEmailSubscription(" "),
	})
	require.ErrorIs(t, err, confirmations.ErrSourceEmpty)
}

// Consent given before the number last withdrew it changes nothing (ADR 0154): the caller is told,
// and the number stays unconfirmed.
func TestAConfirmationOlderThanTheWithdrawalIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	number := fixtures.ContactTexterPhone
	stopped := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.SmsStopObserved{
		WorkspaceID: fixtures.AcmeID, Phone: number, Via: events.UnsubscribedByKeyword, DedupID: "stop", ObservedAt: stopped,
	}))

	given := confirmations.New(env.Bus, unsubscribes.New(env.Bus), func() time.Time { return stopped.Add(-time.Hour) })
	_, err := given.Confirm(t.Context(), scoped.New(env.DB, fixtures.AcmeID), confirmations.ConfirmInput{
		Channel: channels.SMS, Destination: number, Evidence: evidence,
	})

	consent, readErr := given.ReadContactSMS(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactTexterID)
	require.NoError(t, readErr)
	require.ErrorIs(t, err, confirmations.ErrSuperseded)
	assert.Nil(t, consent.Confirmation)
}

// A double opt-in link followed before the address left everything changes nothing, and is in the
// Contact's history as such. Fixture: ContactInitechLeft left everything, by a one-click request, on
// 5 January 2026.
func TestALateDoubleOptInIsRecordedAsChangingNothing(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.InitechID)
	left := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)

	followed := confirmations.New(env.Bus, unsubscribes.New(env.Bus), func() time.Time { return left.Add(-time.Minute) })
	target := linktarget.Confirmation{
		WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactInitechLeftID, Destination: fixtures.ContactInitechLeftEmail,
	}
	err := env.Bus.WithinScopedTx(t.Context(), events.Ingest(s), func(ts *scoped.Scoped) error {
		return followed.RecordConfirmationIn(t.Context(), ts, target, env.ConfirmationProof(t, target))
	})

	require.NoError(t, err)
	history := env.Unscoped.Event.Query().Where(
		event.ContactID(fixtures.ContactInitechLeftID), event.Action(systemevent.ContactConsentSuperseded),
	).AllX(t.Context())
	confirmed := s.Confirmation().Query().Where(confirmation.DestinationEQ(fixtures.ContactInitechLeftEmail)).ExistX(t.Context())
	assert.False(t, confirmed)
	observations := lo.Map(history, func(e *ent.Event, _ int) map[string]any { return e.Properties })
	require.Equal(t, []map[string]any{{"channel": "email", "observation": "start"}}, observations)
	assert.Equal(t, left.Add(-time.Minute), history[0].OccurredAt.UTC())
}
