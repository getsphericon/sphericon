package inbox_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type recordingCapturer struct{ got []messaging.Captured }

func (r *recordingCapturer) Capture(_ context.Context, c messaging.Captured) error {
	r.got = append(r.got, c)
	return nil
}

func build(t *testing.T, capturer messaging.Capturer) messaging.EmailSender {
	t.Helper()
	catalog := messaging.NewCatalog(inbox.Descriptor())
	sender, err := catalog.BuildEmail(providers.Provider(inbox.ID), []byte("{}"), messaging.Deps{Capturer: capturer})
	require.NoError(t, err)
	return sender
}

func TestSendKeepsTheMessageWithItsHeadersAndLinksAndConfirmsDelivery(t *testing.T) {
	capturer := &recordingCapturer{}
	sender := build(t, capturer)

	receipt, err := sender.Send(t.Context(), messaging.EmailMessage{
		From: "news@example.com", FromName: "News", To: "ada@example.com", Subject: "Hello",
		HTML:               `<p><a href="https://example.com/a">a</a> <a href="https://example.com/b">b</a> <a href="https://example.com/a">again</a></p>`,
		Text:               "Hello",
		ListUnsubscribeURL: "https://example.com/u/1",
	})
	require.NoError(t, err)

	assert.True(t, receipt.DeliveryConfirmed)
	messageIDs := lo.Map(capturer.got, func(c messaging.Captured, _ int) string { return c.MessageID })
	require.Equal(t, []string{receipt.MessageID}, messageIDs)
	kept := capturer.got[0]
	assert.Equal(t, []string{"https://example.com/a", "https://example.com/b"}, kept.Links, "distinct, in order")
	names := lo.Map(kept.Headers, func(h messaging.Header, _ int) string { return h.Name })
	assert.Contains(t, names, "From")
	assert.Contains(t, names, "To")
	assert.Contains(t, names, "Subject")
	assert.Contains(t, names, "Message-ID")
	assert.Contains(t, names, "List-Unsubscribe")
	assert.Contains(t, names, "List-Unsubscribe-Post")
}

func TestSendKeepsANonASCIISubjectReadable(t *testing.T) {
	capturer := &recordingCapturer{}
	sender := build(t, capturer)
	// Long enough to go out as several encoded-words on folded lines.
	subject := "Привет, Ада! Ваш заказ №42 собран и уже едет к вам — следите за посылкой"

	receipt, err := sender.Send(t.Context(), messaging.EmailMessage{
		From: "news@example.com", To: "ada@example.com", Subject: subject, Text: "x",
	})
	require.NoError(t, err)

	messageIDs := lo.Map(capturer.got, func(c messaging.Captured, _ int) string { return c.MessageID })
	require.Equal(t, []string{receipt.MessageID}, messageIDs)
	got, ok := lo.Find(capturer.got[0].Headers, func(h messaging.Header) bool { return h.Name == "Subject" })
	require.True(t, ok)
	assert.Equal(t, subject, got.Value)
}

func TestTheInboxDeliversNowhereOutsideAndReportsItsOwnCeiling(t *testing.T) {
	sender := build(t, &recordingCapturer{})

	assert.False(t, messaging.DeliversOutside(sender))
	reader, ok := messaging.AsQuotaReader(sender)
	require.True(t, ok)
	quota, err := reader.SendQuota(t.Context())
	require.NoError(t, err)
	require.NotNil(t, quota.PerDay)
	assert.Equal(t, inbox.PerDay, *quota.PerDay)
	assert.Nil(t, quota.PerSecond)
}

func TestSendWithoutAPlaceToKeepTheMessageFails(t *testing.T) {
	sender := build(t, nil)

	_, err := sender.Send(t.Context(), messaging.EmailMessage{From: "a@example.com", To: "b@example.com", Subject: "x", Text: "x"})

	require.ErrorIs(t, err, inbox.ErrNoCapturer)
}

type failingCapturer struct{ err error }

func (f failingCapturer) Capture(context.Context, messaging.Captured) error { return f.err }

// A capture that timed out or lost its connection may have kept the message: it is ambiguous. One
// the store refused is not (ADR 0245).
func TestSendClassifiesAFailedCaptureByWhetherItMayHaveBeenKept(t *testing.T) {
	msg := messaging.EmailMessage{From: "a@example.com", To: "b@example.com", Subject: "x", Text: "x"}

	_, err := build(t, failingCapturer{err: fmt.Errorf("commit: %w", context.DeadlineExceeded)}).Send(t.Context(), msg)
	require.ErrorIs(t, err, messaging.ErrAmbiguous)

	_, err = build(t, failingCapturer{err: errors.New("constraint failed")}).Send(t.Context(), msg)
	require.Error(t, err)
	assert.NotErrorIs(t, err, messaging.ErrAmbiguous)
}
