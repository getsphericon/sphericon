package outboundmessages_test

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smtp"
	"github.com/getsphericon/sphericon/internal/kernel/emailaddress"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// wireSender is an SMTP sender whose connection is the bytes messaging.BuildSignedMessage makes: the
// message as the SMTP provider puts it on the wire, kept for the test to read.
type wireSender struct {
	messaging.EmailSender

	wires *[]messaging.Wire
}

func (s wireSender) DefaultFrom() (address emailaddress.Address, name string) {
	return s.EmailSender.(messaging.DefaultFromer).DefaultFrom()
}

var _ messaging.DefaultFromer = (*wireSender)(nil)

func (s wireSender) Send(_ context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	wire, err := messaging.BuildSignedMessage(msg)
	if err != nil {
		return messaging.Receipt{}, err
	}
	*s.wires = append(*s.wires, wire)
	return messaging.Receipt{MessageID: wire.MessageID}, nil
}

// An SMTP Integration whose default From is on the Unicode form of a verified Sending domain sends a
// message with no From of its own. The message carries the ASCII From and is signed by the ASCII
// domain (ADR 0244, #2587).
func TestAnSMTPIntegrationWithAUnicodeDefaultFromSendsTheASCIIFromSigned(t *testing.T) {
	const unicode, ascii = "пример.рф", "xn--e1afmkfd.xn--p1ai"
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	// test writes: the Sending domain is created through its module, the state the send needs.
	created, err := testhelper.Module[*sendingdomains.Module](env).Create(ctx, s, sendingdomains.CreateInput{Domain: unicode})
	require.NoError(t, err)
	require.Equal(t, ascii, created.Domain.Domain)
	// test writes: the Sending domain is verified here, the state the send needs.
	env.Unscoped.SendingDomain.Update().Where(sendingdomain.Domain(ascii)).SetVerifiedAt(time.Now()).ExecX(ctx)
	raw := fmt.Sprintf(`{"host":"smtp.acme.test","port":587,"from":%q,"fromName":"Acme"}`, "Info@"+unicode)
	built, err := smtp.NewDescriptor(true).Build([]byte(raw), messaging.Deps{})
	require.NoError(t, err)
	smtpSender, ok := built.(messaging.EmailSender)
	require.True(t, ok)
	var wires []messaging.Wire
	m := withSenders(env, senders{sender: wireSender{EmailSender: smtpSender, wires: &wires}})

	res, err := m.Send(ctx, s, transactional("tx:idn-default-from", "someone@example.com"))

	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	require.NotEmpty(t, wires)
	wire := wires[len(wires)-1]
	msg, err := mail.ReadMessage(strings.NewReader(string(wire.Bytes)))
	require.NoError(t, err)
	from, err := mail.ParseAddress(msg.Header.Get("From"))
	require.NoError(t, err)
	assert.Equal(t, "info@"+ascii, from.Address, "the From header is on the ASCII domain")
	assert.Equal(t, "<info@"+ascii+">", wire.Sender, "and so is the envelope sender")
	assert.Regexp(t, `(?s)\bd=`+ascii+`;`, msg.Header.Get("DKIM-Signature"), "signed by the ASCII domain")
}
