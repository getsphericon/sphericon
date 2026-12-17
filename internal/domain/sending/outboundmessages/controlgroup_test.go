package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// The Control group receives no marketing (ADR 0163), but a Transactional message and a
// Confirmation still reach it: Controlled's open period draws its Member into the group.

// controlledSender is the test inbox sending as Controlled's Sending domain, as it does as Acme's.
type controlledSender struct{ *testhelper.CapturingSender }

func (controlledSender) DefaultFrom() (address emailaddress.Address, name string) {
	return "hello@" + fixtures.SendingDomainControlledDomain, "Controlled"
}

var _ messaging.DefaultFromer = (*controlledSender)(nil)

// controlledModule is the module over the inbox sending as Controlled.
func controlledModule(env *testhelper.TestEnv) *outboundmessages.Module {
	return outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), senders{sender: controlledSender{env.CustomerMail}},
		messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env),
		outboundmessages.Deps{}, outboundmessages.Config{}, testhelper.Module[app.Clock](env))
}

func TestATransactionalSendReachesTheControlGroup(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := controlledModule(env).SendTransactional(t.Context(), env.DB.Scoped(fixtures.ControlledID), outboundmessages.TransactionalRequest{
		TemplateID: fixtures.TemplateControlledWithVariablesID, Destination: fixtures.ContactControlledMemberEmail,
	})
	require.NoError(t, err)

	assert.Equal(t, outboundmessage.DeliveryStateSent, res.DeliveryState)
}

func TestAConfirmationReachesTheControlGroup(t *testing.T) {
	env := testhelper.Setup(t)

	member := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactControlledMemberID)
	request := outboundmessages.Confirmation(outboundmessages.ConfirmationMessage{
		Request: "confirmation:holdout", Contact: member, AskedBy: outboundmessages.AskedByWorkspace,
		Email: workspaces.ConfirmationEmail{
			FromEmail: "hello@" + fixtures.SendingDomainControlledDomain, FromName: "Controlled", Subject: "Confirm {{ email }}", Intro: "Hi",
		},
	})

	res, err := controlledModule(env).Send(t.Context(), env.DB.Scoped(fixtures.ControlledID), request)
	require.NoError(t, err)

	assert.Equal(t, outboundmessages.Sent, res.Outcome)
}
