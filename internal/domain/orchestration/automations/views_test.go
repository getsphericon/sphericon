package automations_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// fromOf is the sender of an Integration whose configured From is address.
type fromOf struct {
	*testhelper.CapturingSender

	address string
}

func (s fromOf) DefaultFrom() (address emailaddress.Address, name string) {
	return emailaddress.Address(s.address), ""
}

var _ messaging.DefaultFromer = (*fromOf)(nil)

// fromByIntegration builds each Integration's sender with the From its id names.
type fromByIntegration map[int64]string

func (f fromByIntegration) EmailSender(_ context.Context, _ *ent.Scoped, integ *ent.Integration) (messaging.EmailSender, error) {
	return fromOf{CapturingSender: &testhelper.CapturingSender{}, address: f[integ.ID]}, nil
}

// An Automation's email step has no From of its own: its save's lint reads its Integration's
// configured From as its sender (ADR 0188), and a no-reply one is a warning.
func TestViewsWarnOnAnEmailStepWhoseIntegrationSendsFromANoReplyAddress(t *testing.T) {
	env := testhelper.Setup(t)
	noReply := "no-reply@" + fixtures.SendingDomainVerifiedDomain
	out := outboundmessages.New(
		outboundmessages.NewRouting(fromByIntegration{
			fixtures.IntegrationAcmeMailgunID: noReply,
			fixtures.IntegrationAcmeDefaultID: "news@" + fixtures.SendingDomainVerifiedDomain,
		}, nil, nil, testhelper.Module[*integrations.Module](env), testhelper.Module[*sendingdomains.Module](env), testhelper.Module[*integrations.Standing](env)),
		outboundmessages.NewLinks(messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](env), testhelper.Module[*integrations.StartLinks](env)),
		outboundmessages.NewClaims(env.Bus, testhelper.Module[*frequencycap.Module](env), testhelper.Module[*providerlimit.Module](env), outboundmessages.Config{}, time.Now),
		testhelper.Module[*outboundmessages.Recipients](env),
		outboundmessages.NewTestDelivery(nil, nil, nil, testhelper.Module[*users.Module](env), time.Now),
		testhelper.Module[*outboundmessages.WorkspacePolicy](env),
	)
	m := automations.New(testhelper.Module[*secrets.Cipher](env), env.Bus, out,
		testhelper.Module[*linkclick.Module](env), testhelper.Module[*rules.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*orders.Revenues](env), time.Now)
	v := automations.NewViews(m)
	mailgun, smtp := int64(fixtures.IntegrationAcmeMailgunID), int64(fixtures.IntegrationAcmeDefaultID)
	// test writes: the Create under test: its result warns of an email step whose Integration sends from a no-reply address
	got, err := v.Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), automations.CreateInput{
		Name: "Senders", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "signup"}}, Steps: steps(emailVia(&mailgun), emailVia(&smtp)),
	})
	require.NoError(t, err)

	// The save gives each step its id: a step is told apart by the Integration it sends through.
	through := map[automationstep.ID]int64{}
	for _, st := range automationstep.All(got.Automation.DraftVersion().Steps) {
		through[st.ID] = *st.Payload.(automationstep.Email).IntegrationID
	}
	senders := map[int64][]string{}
	for _, sw := range got.Warnings {
		senders[through[sw.Step]] = lo.FilterMap(sw.Warnings, func(f emailrender.Finding, _ int) (string, bool) {
			return f.Detail, f.Code == emailrender.CodeNoReplySender
		})
	}
	assert.Equal(t, []string{noReply}, senders[mailgun])
	assert.Empty(t, senders[smtp], "a normal From is no warning")
}
