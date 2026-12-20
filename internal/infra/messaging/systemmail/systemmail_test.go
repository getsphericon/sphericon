package systemmail_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	sharedses "github.com/getsphericon/integrations/providers/ses"
	"github.com/samber/lo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/registry"
	"github.com/getsphericon/sphericon/internal/infra/messaging/ses"
	"github.com/getsphericon/sphericon/internal/infra/messaging/systemmail"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// relayConfig is a system mail configuration whose SMTP relay is the sink.
func relayConfig(sink *testhelper.MailSink) *config.Config {
	return &config.Config{SMTPHost: sink.Host, SMTPPort: sink.Port, SystemEmailFrom: "noreply@example.test"}
}

// sendOne sends a message without a From of its own through sender and returns what the relay got.
func sendOne(t *testing.T, sender messaging.EmailSender, sink *testhelper.MailSink) testhelper.SunkMail {
	t.Helper()
	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "owner@example.test", Subject: "Notice", Text: "hello"})
	require.NoError(t, err)
	got := sink.Messages()
	subjects := lo.Map(got, func(m testhelper.SunkMail, _ int) string { return m.Header.Get("Subject") })
	require.Equal(t, []string{"Notice"}, subjects)
	return got[0]
}

func TestSenderMailsThroughTheSMTPRelayFromTheSystemAddress(t *testing.T) {
	sink := testhelper.NewMailSink(t)
	cfg := relayConfig(sink)
	cfg.SystemEmailFromName = "Example Mail"
	cfg.SystemEmailReplyTo = "replies@example.test"

	sender, err := systemmail.Sender(cfg, registry.Default())
	require.NoError(t, err)

	got := sendOne(t, sender, sink)
	from, err := mail.ParseAddress(got.Header.Get("From"))
	require.NoError(t, err)
	assert.Equal(t, mail.Address{Name: "Example Mail", Address: "noreply@example.test"}, *from)
	replyTo, err := mail.ParseAddress(got.Header.Get("Reply-To"))
	require.NoError(t, err)
	assert.Equal(t, "replies@example.test", replyTo.Address)
}

func TestSenderNamesTheSystemMailSphericonByDefault(t *testing.T) {
	sink := testhelper.NewMailSink(t)

	sender, err := systemmail.Sender(relayConfig(sink), registry.Default())
	require.NoError(t, err)

	from, err := mail.ParseAddress(sendOne(t, sender, sink).Header.Get("From"))
	require.NoError(t, err)
	assert.Equal(t, "sphericon", from.Name)
}

// Any provider name but "ses" is the SMTP relay, the documented default.
func TestSenderUsesTheSMTPRelayForAnyProviderButSES(t *testing.T) {
	sink := testhelper.NewMailSink(t)
	cfg := relayConfig(sink)
	cfg.SystemEmailProvider = "anything"

	sender, err := systemmail.Sender(cfg, registry.Default())
	require.NoError(t, err)

	got := sendOne(t, sender, sink)
	assert.Equal(t, []string{"owner@example.test"}, got.Rcpt)
}

// sesAPI stands in for the SES API the system sender reaches: it accepts every SendEmail and keeps
// the raw message it carried.
type sesAPI struct {
	mime []byte
}

func (a *sesAPI) Do(r *http.Request) (*http.Response, error) {
	var in struct {
		Content struct {
			Raw struct {
				Data []byte `json:"Data"`
			} `json:"Raw"`
		} `json:"Content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, err
	}
	a.mime = in.Content.Raw.Data
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"MessageId":"ses-1"}`)),
		Request:    r,
	}, nil
}

func TestSenderMailsThroughSESFromTheSystemAddress(t *testing.T) {
	api := &sesAPI{}
	cfg := &config.Config{
		SystemEmailProvider: providers.ID("ses"), SystemEmailFrom: "noreply@example.test", SystemEmailFromName: "Example Mail",
		SystemEmailReplyTo: "replies@example.test",
		SESRegion:          "eu-west-1", SESAccessKeyID: "AKIA", SESSecretAccessKey: "shh",
	}

	sender, err := systemmail.Sender(cfg, messaging.NewCatalog(ses.NewDescriptor(api)))
	require.NoError(t, err)
	_, err = sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "owner@example.test", Subject: "Notice", Text: "hello"})
	require.NoError(t, err)

	msg, err := mail.ReadMessage(bytes.NewReader(api.mime))
	require.NoError(t, err)
	from, err := mail.ParseAddress(msg.Header.Get("From"))
	require.NoError(t, err)
	assert.Equal(t, mail.Address{Name: "Example Mail", Address: "noreply@example.test"}, *from)
	replyTo, err := mail.ParseAddress(msg.Header.Get("Reply-To"))
	require.NoError(t, err)
	assert.Equal(t, "replies@example.test", replyTo.Address)
}

func TestSenderSetsNoReplyToWhenTheSettingIsEmpty(t *testing.T) {
	sink := testhelper.NewMailSink(t)
	sender, err := systemmail.Sender(relayConfig(sink), registry.Default())
	require.NoError(t, err)

	got := sendOne(t, sender, sink)

	assert.Empty(t, got.Header.Get("Reply-To"))
}

func TestSenderKeepsAReplyToTheMessageNamesItself(t *testing.T) {
	sink := testhelper.NewMailSink(t)
	cfg := relayConfig(sink)
	cfg.SystemEmailReplyTo = "replies@example.test"
	sender, err := systemmail.Sender(cfg, registry.Default())
	require.NoError(t, err)

	_, err = sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "owner@example.test", Subject: "Notice", Text: "hello", ReplyTo: "own@example.test"})
	require.NoError(t, err)

	assert.Contains(t, sink.Messages()[0].Header.Get("Reply-To"), "own@example.test")
}

func TestSenderRefusesAnInvalidReplyToAsAnInvalidSenderConfiguration(t *testing.T) {
	cfg := &config.Config{SMTPHost: "127.0.0.1", SMTPPort: 25, SystemEmailFrom: "noreply@example.test", SystemEmailReplyTo: "Replies <replies@example.test>"}

	_, err := systemmail.Sender(cfg, registry.Default())

	require.ErrorIs(t, err, messaging.ErrSenderConfiguration)
}

// sesConfig is a system mail configuration for the SES route with the given Reply-To setting.
func sesConfig(replyTo string) *config.Config {
	return &config.Config{
		SystemEmailProvider: providers.ID("ses"), SystemEmailFrom: "noreply@example.test", SystemEmailReplyTo: replyTo,
		SESRegion: "eu-west-1", SESAccessKeyID: "AKIA", SESSecretAccessKey: "shh",
	}
}

func TestSenderSetsNoReplyToThroughSESWhenTheSettingIsEmpty(t *testing.T) {
	api := &sesAPI{}
	sender, err := systemmail.Sender(sesConfig(""), messaging.NewCatalog(ses.NewDescriptor(api)))
	require.NoError(t, err)

	_, err = sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "owner@example.test", Subject: "Notice", Text: "hello"})
	require.NoError(t, err)

	msg, err := mail.ReadMessage(bytes.NewReader(api.mime))
	require.NoError(t, err)
	assert.Empty(t, msg.Header.Get("Reply-To"))
}

func TestSenderRefusesAnInvalidReplyToThroughSESAsAnInvalidSenderConfiguration(t *testing.T) {
	_, err := systemmail.Sender(sesConfig("Replies <replies@example.test>"), messaging.NewCatalog(ses.NewDescriptor(&sesAPI{})))

	require.ErrorIs(t, err, messaging.ErrSenderConfiguration)
}

func TestSystemSESRemainsEmbeddedDuringWorkspaceExecutorOutage(t *testing.T) {
	api := &sesAPI{}
	embedded := providerexec.NewRegistry()
	require.NoError(t, embedded.Register(sharedses.NewWithHTTPClient(api)))
	remote, err := grpc.NewClient("passthrough:///outage", grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	require.NoError(t, remote.Close())
	router, err := providerexecutor.New(embedded, map[string]providerexec.Executor{"remote": providerexec.NewRemote(remote)},
		providerexecutor.Policy{Routes: map[string]string{sharedses.ID: "remote"}})
	require.NoError(t, err)
	workspaceDescriptor := ses.RoutedDescriptor(router)
	workspace, err := messaging.NewCatalog(workspaceDescriptor).BuildEmail(providers.ID("ses"),
		[]byte(`{"region":"eu-west-1","accessKeyId":"fixture","secretAccessKey":"fixture","from":"workspace@example.test"}`),
		messaging.Deps{})
	require.NoError(t, err)

	message := messaging.EmailMessage{Unsigned: true, To: "owner@example.test", Text: "hello"}
	_, err = workspace.Send(t.Context(), message)
	// Discovery failed before handover, so only this Workspace send can be retried.
	require.ErrorIs(t, err, messaging.ErrBusy)
	require.Empty(t, api.mime)

	sender, err := systemmail.Sender(sesConfig(""), messaging.NewCatalog(ses.RoutedDescriptor(embedded)))
	require.NoError(t, err)
	receipt, err := sender.Send(t.Context(), message)
	require.NoError(t, err)
	assert.Equal(t, "ses-1", receipt.MessageID)
}
