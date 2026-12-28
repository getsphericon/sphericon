package messaging_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// outcomeSender answers a From and a receipt, or err when it is set.
func outcomeSender(err error) *DefaultFromSenderMock {
	return &DefaultFromSenderMock{
		SendFunc: func(context.Context, messaging.EmailMessage) (messaging.Receipt, error) {
			return messaging.Receipt{MessageID: "m1"}, err
		},
		DefaultFromFunc: func() (emailaddress.Address, string) { return "from@example.com", "From" },
	}
}

// Email senders count accepted and error per provider, with
// no other label.
func TestEmailSenderCountsSendOutcomes(t *testing.T) {
	metricstest.StartMetrics(t)
	failing := errors.New("provider down")
	ctx := t.Context()

	smtp := resolved(t, providers.ID("smtp"), outcomeSender(nil))
	_, err := smtp.Send(ctx, messaging.EmailMessage{})
	require.NoError(t, err)
	_, err = smtp.Send(ctx, messaging.EmailMessage{})
	require.NoError(t, err)

	ses := resolved(t, providers.ID("ses"), outcomeSender(failing))
	_, err = ses.Send(ctx, messaging.EmailMessage{})
	require.ErrorIs(t, err, failing)

	scrape := metricstest.ScrapeMetrics(t)
	smtpAccepted := scrape.Value(t, "email_send_outcomes_total", map[string]string{"provider": "smtp", "status": "accepted"})
	assert.InDelta(t, 2, smtpAccepted, 0)
	sesErrors := scrape.Value(t, "email_send_outcomes_total", map[string]string{"provider": "ses", "status": "error"})
	assert.InDelta(t, 1, sesErrors, 0)

	// The decorator keeps the optional DefaultFromer the send path relies on.
	addr, _ := messaging.EffectiveFrom(smtp, "", "")
	assert.Equal(t, "from@example.com", addr.String())
}

// A provider that says "slow down" or "daily quota spent" defers the message
// (ADR 0023): it is not a failed send, so it must not feed the error ratio.
func TestEmailSenderCountsDeferralsApartFromErrors(t *testing.T) {
	metricstest.StartMetrics(t)
	ctx := t.Context()
	for _, failure := range []error{
		fmt.Errorf("throttled: %w", messaging.ErrBusy),
		fmt.Errorf("daily: %w", messaging.ErrQuotaExceeded),
		fmt.Errorf("daily: %w", messaging.ErrQuotaExceeded),
		errors.New("rejected"),
	} {
		_, err := resolved(t, providers.ID("ses"), outcomeSender(failure)).Send(ctx, messaging.EmailMessage{})
		require.ErrorIs(t, err, failure)
	}

	scrape := metricstest.ScrapeMetrics(t)
	labels := func(status string) map[string]string {
		return map[string]string{"provider": "ses", "status": status}
	}
	busy := scrape.Value(t, "email_send_outcomes_total", labels("busy"))
	assert.InDelta(t, 1, busy, 0)
	quotaExceeded := scrape.Value(t, "email_send_outcomes_total", labels("quota_exceeded"))
	assert.InDelta(t, 2, quotaExceeded, 0)
	errored := scrape.Value(t, "email_send_outcomes_total", labels("error"))
	assert.InDelta(t, 1, errored, 0)
}
