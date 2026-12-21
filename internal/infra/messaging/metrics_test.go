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
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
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

// Senders built through the catalog count accepted and error per provider, with
// no other label.
func TestCatalogSenderCountsSendOutcomes(t *testing.T) {
	metricstest.StartMetrics(t)
	failing := errors.New("provider down")
	catalog := messaging.NewCatalog(
		messaging.ProviderDescriptor{
			Provider: providers.ID("smtp"),
			Channel:  channels.Email,
			Build:    func([]byte, messaging.Deps) (any, error) { return outcomeSender(nil), nil },
		},
		messaging.ProviderDescriptor{
			Provider: providers.ID("ses"),
			Channel:  channels.Email,
			Build:    func([]byte, messaging.Deps) (any, error) { return outcomeSender(failing), nil },
		},
	)
	ctx := t.Context()

	smtp, err := catalog.BuildEmail(providers.ID("smtp"), nil, messaging.Deps{})
	require.NoError(t, err)
	_, err = smtp.Send(ctx, messaging.EmailMessage{})
	require.NoError(t, err)
	_, err = smtp.Send(ctx, messaging.EmailMessage{})
	require.NoError(t, err)

	ses, err := catalog.BuildEmail(providers.ID("ses"), nil, messaging.Deps{})
	require.NoError(t, err)
	_, err = ses.Send(ctx, messaging.EmailMessage{})
	require.ErrorIs(t, err, failing)

	scrape := metricstest.ScrapeMetrics(t)
	smtpAccepted := scrape.Value(t, "email_send_outcomes_total", map[string]string{"provider": "smtp", "status": "accepted"})
	assert.InDelta(t, 2, smtpAccepted, 0)
	sesErrors := scrape.Value(t, "email_send_outcomes_total", map[string]string{"provider": "ses", "status": "error"})
	assert.InDelta(t, 1, sesErrors, 0)

	// The decorator keeps the optional DefaultFromer the send path relies on.
	from, ok := smtp.(messaging.DefaultFromer)
	require.True(t, ok)
	addr, _ := from.DefaultFrom()
	assert.Equal(t, "from@example.com", addr.String())
}

// SES bounce and complaint notifications count under provider "ses".
func TestRecordSendOutcomeBounceAndComplaint(t *testing.T) {
	metricstest.StartMetrics(t)
	messaging.RecordSendOutcome(t.Context(), string(providers.ID("ses")), messaging.SendBounce)
	messaging.RecordSendOutcome(t.Context(), string(providers.ID("ses")), messaging.SendComplaint)

	scrape := metricstest.ScrapeMetrics(t)
	bounces := scrape.Value(t, "email_send_outcomes_total", map[string]string{"provider": "ses", "status": "bounce"})
	assert.InDelta(t, 1, bounces, 0)
	complaints := scrape.Value(t, "email_send_outcomes_total", map[string]string{"provider": "ses", "status": "complaint"})
	assert.InDelta(t, 1, complaints, 0)
}

// A provider that says "slow down" or "daily quota spent" defers the message
// (ADR 0023): it is not a failed send, so it must not feed the error ratio.
func TestCatalogSenderCountsDeferralsApartFromErrors(t *testing.T) {
	metricstest.StartMetrics(t)
	catalog := messaging.NewCatalog(messaging.ProviderDescriptor{
		Provider: providers.ID("ses"),
		Channel:  channels.Email,
		Build: func(cfg []byte, _ messaging.Deps) (any, error) {
			switch string(cfg) {
			case "busy":
				return outcomeSender(fmt.Errorf("throttled: %w", messaging.ErrBusy)), nil
			case "quota":
				return outcomeSender(fmt.Errorf("daily: %w", messaging.ErrQuotaExceeded)), nil
			default:
				return outcomeSender(errors.New("rejected")), nil
			}
		},
	})
	ctx := t.Context()
	for _, cfg := range []string{"busy", "quota", "quota", "other"} {
		s, err := catalog.BuildEmail(providers.ID("ses"), []byte(cfg), messaging.Deps{})
		require.NoError(t, err)
		_, err = s.Send(ctx, messaging.EmailMessage{})
		require.Error(t, err)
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
