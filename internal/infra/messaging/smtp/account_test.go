package smtp_test

import (
	"context"
	"testing"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smtp"
)

type recordingExecutor struct{ sent *v1.SendEmailRequest }

func (e *recordingExecutor) SendEmail(_ context.Context, req *v1.SendEmailRequest) (*v1.SendEmailResponse, error) {
	e.sent = req
	return &v1.SendEmailResponse{Outcome: v1.SendOutcome_SEND_OUTCOME_ACCEPTED}, nil
}

// A Provider such as Mailgun finds its relay by a setting of its own, which must reach its adapter.
func TestASendHandsTheAdapterTheSettingsOfItsConnection(t *testing.T) {
	executor := &recordingExecutor{}
	built, err := smtp.RoutedDescriptor(false, executor).Build([]byte(`{"executorProvider":"mailgun","host":"smtp.eu.mailgun.org","port":587,
		"from":"news@acme.test","account":{"region":"eu","port":"587","username":"mailer","password":"p"}}`), messaging.Deps{})
	require.NoError(t, err)
	sender, ok := built.(messaging.EmailSender)
	require.True(t, ok)

	_, err = sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "ada@example.com", Subject: "Hi", HTML: "<p>Hi</p>"})

	require.NoError(t, err)
	assert.Equal(t, "mailgun", executor.sent.GetProviderId())
	assert.Equal(t, map[string]string{"region": "eu", "port": "587", "username": "mailer", "password": "p"}, executor.sent.GetCredentials())
}
