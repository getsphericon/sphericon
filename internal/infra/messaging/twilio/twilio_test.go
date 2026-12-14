package twilio_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio"
)

func TestFromKindNamesWhatTwilioSendsFrom(t *testing.T) {
	cases := map[string]messaging.SMSFromKind{
		"+15017250604":                       messaging.SMSFromNumber,
		"Acme Shop":                          messaging.SMSFromAlphanumeric,
		"ACME":                               messaging.SMSFromAlphanumeric,
		"MG9752274e9e519418a7406176694466fa": messaging.SMSFromMessagingService,
	}
	for from, want := range cases {
		got, ok := twilio.FromKind(from)
		assert.True(t, ok, from)
		assert.Equal(t, want, got, from)
	}
	for _, from := range []string{"", "15017250604", "+0123456789", "Acme Shop Online", "12345", "Acme!", "+1 501 725 0604"} {
		_, ok := twilio.FromKind(from)
		assert.False(t, ok, "%q is no sender", from)
	}
}

// Twilio's answer to a send is sorted by whom it concerns (ADR 0079): the account, the rate, the
// number, a number that reaches no handset, or nothing anyone can tell.
func TestClassifySortsTwilioRefusalsByWhomTheyConcern(t *testing.T) {
	cases := []struct {
		name   string
		status int
		code   int
		want   messaging.SMSRefusal
		// from is the kind of sender the Integration sends from, "" for any.
		from messaging.SMSFromKind
	}{
		{"credentials refused", 401, 20003, messaging.SMSRefusalAccount, ""},
		{"a 401 with any code", 401, 0, messaging.SMSRefusalAccount, ""},
		{"a 403", 403, 0, messaging.SMSRefusalAccount, ""},
		{"account not active", 400, 20005, messaging.SMSRefusalAccount, ""},
		{"invalid From", 400, 21212, messaging.SMSRefusalAccount, ""},
		{"From not the account's", 400, 21606, messaging.SMSRefusalAccount, ""},
		{"a number not message-capable", 400, 21606, messaging.SMSRefusalAccount, messaging.SMSFromNumber},
		{"a Messaging Service's number not message-capable", 400, 21606, messaging.SMSRefusalAccount, messaging.SMSFromMessagingService},
		{"a sender ID the To's country does not take", 400, 21606, messaging.SMSRefusalDestination, messaging.SMSFromAlphanumeric},
		{"From not a Twilio number", 400, 21659, messaging.SMSRefusalAccount, ""},
		{"From and account mismatch", 400, 21660, messaging.SMSRefusalAccount, ""},
		{"no such Messaging Service", 400, 21701, messaging.SMSRefusalAccount, ""},
		{"Messaging Service with no numbers", 400, 21704, messaging.SMSRefusalAccount, ""},
		{"too many requests", 429, 20429, messaging.SMSRefusalRate, ""},
		{"a 429 with any code", 429, 0, messaging.SMSRefusalRate, ""},
		{"queue full", 400, 21611, messaging.SMSRefusalRate, ""},
		{"send rate between two numbers", 400, 14107, messaging.SMSRefusalRate, ""},
		{"invalid To", 400, 21211, messaging.SMSRefusalDestination, ""},
		{"To region not permitted", 400, 21408, messaging.SMSRefusalDestination, ""},
		{"unverified To on a trial", 400, 21608, messaging.SMSRefusalDestination, ""},
		{"To and From do not work together", 400, 21612, messaging.SMSRefusalDestination, ""},
		{"To texted STOP to the sender", 400, 21610, messaging.SMSRefusalOptedOut, ""},
		{"not a mobile number", 400, 21614, messaging.SMSRefusalDeadNumber, ""},
		{"unknown handset", 400, 30005, messaging.SMSRefusalDeadNumber, ""},
		{"landline", 400, 30006, messaging.SMSRefusalDeadNumber, ""},
		{"carrier filter", 400, 30007, messaging.SMSRefusalAmbiguous, ""},
		{"handset unreachable", 400, 30003, messaging.SMSRefusalAmbiguous, ""},
		{"an unknown code", 400, 29999, messaging.SMSRefusalAmbiguous, ""},
		{"a server error", 500, 20500, messaging.SMSRefusalTransient, ""},
		{"a 503 with any code", 503, 0, messaging.SMSRefusalTransient, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := twilio.Classify(tc.status, tc.code, tc.from)

			assert.Equal(t, tc.want, got)
		})
	}
}

// A transport error after the request was written may mean Twilio took the message: it is
// ambiguous. An answer, even a server error, and a failure before the request was written are not
// (ADR 0245).
func TestSendClassifiesTransportErrorsByWhetherTheRequestWasWritten(t *testing.T) {
	cfg := twilio.Config{AccountSID: "AC" + strings.Repeat("a", 32), Secret: "secret", From: "+15017250604"}
	msg := messaging.SMSMessage{To: "+15558675310", Body: "hi", StatusCallback: "https://example.com/hook"}
	send := func(t *testing.T, ctx context.Context, url string) error {
		t.Helper()
		account, err := twilio.New(url, cfg)
		require.NoError(t, err)
		_, err = account.Send(ctx, msg)
		return err
	}

	t.Run("a connection closed after the request was read is ambiguous", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, copyErr := io.Copy(io.Discard, r.Body)
			assert.NoError(t, copyErr)
			conn, _, err := w.(http.Hijacker).Hijack()
			assert.NoError(t, err)
			assert.NoError(t, conn.Close())
		}))
		t.Cleanup(srv.Close)
		err := send(t, t.Context(), srv.URL)
		require.ErrorIs(t, err, messaging.ErrAmbiguous)
		assert.NotContains(t, err.Error(), cfg.Secret)
	})

	t.Run("an answer that never came is ambiguous", func(t *testing.T) {
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
		t.Cleanup(srv.Close)
		t.Cleanup(func() { close(release) })
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		t.Cleanup(cancel)
		err := send(t, ctx, srv.URL)
		require.ErrorIs(t, err, messaging.ErrAmbiguous)
	})

	t.Run("a refused connection is not ambiguous", func(t *testing.T) {
		srv := httptest.NewServer(http.NotFoundHandler())
		url := srv.URL
		srv.Close()
		err := send(t, t.Context(), url)
		require.Error(t, err)
		assert.NotErrorIs(t, err, messaging.ErrAmbiguous)
	})

	t.Run("a server error is an answer, not ambiguous", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, writeErr := io.WriteString(w, `{"code":20500,"message":"Internal Server Error","status":503}`)
			assert.NoError(t, writeErr)
		}))
		t.Cleanup(srv.Close)
		err := send(t, t.Context(), srv.URL)
		require.Error(t, err)
		require.NotErrorIs(t, err, messaging.ErrAmbiguous)
		_, isSMSError := errors.AsType[*messaging.SMSError](err)
		assert.True(t, isSMSError)
	})
}
