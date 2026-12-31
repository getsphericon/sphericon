package messaging_test

import (
	"bufio"
	"bytes"
	"context"
	"net/textproto"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/ses"
	"github.com/getsphericon/integrations/providers/smtp"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/dkimtest"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
)

type feedbackRelay struct {
	integrationexecutor.Registry

	request *integrationv1.SendEmailRequest
}

func (r *feedbackRelay) SendEmail(_ context.Context, req *integrationv1.SendEmailRequest) (*integrationv1.SendEmailResponse, error) {
	r.request = req
	return &integrationv1.SendEmailResponse{Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED}}, nil
}

func sendFeedback(t *testing.T, manifest *integrationv1.ProviderManifest, sender string, origin *messaging.Origin) (headers textproto.MIMEHeader, signed []string, settings map[string]string) {
	t.Helper()
	keys := dkimtest.New(t, "example.com")
	relay := new(feedbackRelay)
	mailer := messaging.ExecutorEmailSender{Address: "from@example.com", Executor: relay, Feedback: messaging.NewFeedback(sender, "fixture").For(manifest)}
	_, err := mailer.Send(t.Context(), messaging.EmailMessage{To: "to@example.com", Subject: "Hello", Text: "Welcome", Origin: origin, DKIMKey: keys.Key()})
	require.NoError(t, err)
	raw := relay.request.GetMime()
	headers, err = textproto.NewReader(bufio.NewReader(bytes.NewReader(raw))).ReadMIMEHeader()
	require.NoError(t, err)
	return headers, keys.Verify(t, raw), relay.request.GetSettings()
}

func TestTheFeedbackHeaderNamesTheOriginAndWorkspaceAndIsSigned(t *testing.T) {
	for _, tc := range []struct {
		surface messagesurface.Surface
		want    string
	}{
		{messagesurface.Broadcast, "b_GW3znBLGSQrPKCOc"}, {messagesurface.Automation, "a_8PsNmwjy89ybYVcS"},
		{messagesurface.Preference, "preference"}, {messagesurface.Confirmation, "confirmation"}, {messagesurface.Transactional, "transactional"}, {messagesurface.Test, "test"},
	} {
		t.Run(string(tc.surface), func(t *testing.T) {
			headers, signed, settings := sendFeedback(t, smtp.New(smtp.Connection{}, false).Manifest, "mailer", &messaging.Origin{Surface: tc.surface, WorkspaceID: 42, OriginID: 42})
			values := headers.Values("Feedback-ID")
			require.Equal(t, []string{tc.want + ":w_rAnOg8LfKkz0qZQL::mailer"}, values)
			require.Contains(t, signed, "Feedback-ID")
			require.NotContains(t, settings, "feedbackIdA")
		})
	}
	headers, signed, _ := sendFeedback(t, smtp.New(smtp.Connection{}, false).Manifest, "mailer", nil)
	values := headers.Values("Feedback-ID")
	require.Equal(t, []string{"notice:::mailer"}, values)
	require.Contains(t, signed, "Feedback-ID")
}

func TestOnlyTheProviderThatAcceptsFeedbackInputsGetsThem(t *testing.T) {
	origin := &messaging.Origin{WorkspaceID: 42, Surface: messagesurface.Test}
	headers, _, settings := sendFeedback(t, ses.New(nil).Manifest, "mailer", origin)
	values := headers.Values("Feedback-ID")
	require.Empty(t, values)
	require.Equal(t, map[string]string{"testSend": "true", "feedbackIdA": "test", "feedbackIdB": "w_rAnOg8LfKkz0qZQL"}, settings)
	headers, _, settings = sendFeedback(t, smtp.NewUnisenderGo(smtp.Connection{}, false).Manifest, "mailer", origin)
	values = headers.Values("Feedback-ID")
	require.Empty(t, values)
	require.Equal(t, map[string]string{"testSend": "true"}, settings)
	headers, _, _ = sendFeedback(t, smtp.New(smtp.Connection{}, false).Manifest, "invalid:sender", origin)
	values = headers.Values("Feedback-ID")
	require.Empty(t, values)
}

func TestFeedbackInputsAndHeaderAreMutuallyExclusive(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		origin := &messaging.Origin{
			Surface:     rapid.SampledFrom([]messagesurface.Surface{messagesurface.Broadcast, messagesurface.Automation}).Draw(rt, "surface"),
			WorkspaceID: rapid.Int64Min(1).Draw(rt, "workspace"),
			OriginID:    rapid.Int64Min(1).Draw(rt, "origin"),
		}
		headers, _, relay := sendFeedback(t, smtp.New(smtp.Connection{}, false).Manifest, "mailer", origin)
		provider, _, inputs := sendFeedback(t, ses.New(nil).Manifest, "mailer", origin)
		signed := headers.Values("Feedback-ID")
		injected := provider.Values("Feedback-ID")
		a, b := inputs["feedbackIdA"], inputs["feedbackIdB"]
		require.NotEmpty(rt, a)
		require.NotEmpty(rt, b)
		require.Equal(rt, []string{a + ":" + b + "::mailer"}, signed)
		require.Empty(rt, injected)
		require.NotContains(rt, relay, "feedbackIdA")
		require.NotContains(rt, relay, "feedbackIdB")
	})
}
