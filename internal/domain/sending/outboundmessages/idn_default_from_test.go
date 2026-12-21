package outboundmessages_test

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/idna"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// wireSender retains the MIME the sender hands to the Provider.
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

// An Email Integration whose default From is on the Unicode form of a verified Sending domain sends a
// message with no From of its own. The message carries the ASCII From and is signed by the ASCII
// domain (ADR 0244, #2587).
func TestAnEmailIntegrationWithAUnicodeDefaultFromSendsTheASCIIFromSigned(t *testing.T) {
	const unicode = "café.fr"
	ascii, err := idna.ToASCII(unicode)
	require.NoError(t, err)
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.UmbrellaID)
	stored, err := s.SendingDomain().Get(ctx, fixtures.SendingDomainUmbrellaIDNID)
	require.NoError(t, err)
	require.Equal(t, ascii, stored.Domain, "the Sending domain is stored in its ASCII form")
	raw := fmt.Sprintf(`{"address":%q,"fromName":"Acme"}`, "Info@"+unicode)
	descriptor := messaging.GenericEmailDescriptor(providerexec.NewRegistry())
	built, err := descriptor.Build([]byte(raw), messaging.Deps{AccountAuthorization: messaging.AccountAuthorization{Provider: providers.ID("example-relay")}})
	require.NoError(t, err)
	sender, ok := built.(messaging.EmailSender)
	require.True(t, ok)
	var wires []messaging.Wire
	m := withSenders(env, senders{sender: wireSender{EmailSender: sender, wires: &wires}})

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
	assert.Equal(t, "info@"+ascii, wire.Sender, "and so is the envelope sender")
	assert.Regexp(t, `(?s)\bd=`+ascii+`;`, msg.Header.Get("DKIM-Signature"), "signed by the ASCII domain")
}
