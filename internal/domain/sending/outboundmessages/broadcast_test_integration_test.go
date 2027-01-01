package outboundmessages_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// perIntegration builds the sender of the Integration it is asked for, as the real resolver does,
// and none for an Integration it does not know.
type perIntegration map[int64]messaging.EmailSender

func (p perIntegration) EmailSender(_ context.Context, _ *scoped.Scoped, integ *ent.Integration) (messaging.EmailSender, error) {
	if integ == nil {
		return nil, messaging.ErrNoProvider
	}
	sender, ok := p[integ.ID]
	if !ok {
		return nil, messaging.ErrNoProvider
	}
	return sender, nil
}

// broadcastTestVia is a Test send of a Broadcast of Acme, which has a verified Sending domain and
// the SMTP default, to its owner.
func broadcastTestVia(env *testhelper.TestEnv, via perIntegration, integrationID *int64) (outboundmessages.Result, error) {
	return broadcastTestTo(env, fixtures.AcmeID, "hello@codebasics.dev", fixtures.OwnerJaneEmail, via, integrationID)
}

// globexBroadcastTestVia is the same for Globex, which has no verified Sending domain and no default.
func globexBroadcastTestVia(env *testhelper.TestEnv, to string, via perIntegration, integrationID *int64) (outboundmessages.Result, error) {
	return broadcastTestTo(env, fixtures.GlobexID, "hello@globex.test", to, via, integrationID)
}

func broadcastTestTo(env *testhelper.TestEnv, workspaceID int64, from, to string, via perIntegration, integrationID *int64) (outboundmessages.Result, error) {
	address, err := emailaddress.Parse(from)
	if err != nil {
		return outboundmessages.Result{}, err
	}
	m := outboundmessages.New(
		outboundmessages.NewRouting(via, nil, nil, testhelper.Module[*integrations.Module](env), testhelper.Module[*sendingdomains.Module](env), testhelper.Module[*integrations.Standing](env)),
		outboundmessages.NewLinks(messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](env), testhelper.Module[*integrations.StartLinks](env)),
		outboundmessages.NewClaims(env.Bus, testhelper.Module[*frequencycap.Module](env), testhelper.Module[*providerlimit.Module](env), outboundmessages.Config{}, time.Now),
		testhelper.Module[*outboundmessages.Recipients](env),
		outboundmessages.NewTestDelivery(env.SystemMail, nil, testhelper.Module[*users.Module](env), time.Now),
		testhelper.Module[*outboundmessages.WorkspacePolicy](env),
	)
	b := outboundmessages.BroadcastTest{Content: outboundmessages.EmailContent{Subject: "Launch", Body: htmlBody, FromEmail: address}, IntegrationID: integrationID}
	// test writes: SendEmailBroadcastTest is the operation under test: every caller asserts which Integration sends the test and its result
	return m.SendEmailBroadcastTest(context.Background(), asJane(env, workspaceID), b, outboundmessages.EmailTestAddress{Email: to})
}

// asJane is the scope of the Workspace acting as Jane, its owner: a Test send she asks for may go
// from the System sender to her own address (ADR 0041).
func asJane(env *testhelper.TestEnv, workspaceID int64) *scoped.Scoped {
	return env.Bus.Act(scoped.New(env.DB, workspaceID), events.Actor{Kind: events.ActorUser, ID: testhelper.ID(fixtures.OwnerJaneID)})
}

// missingIntegrationID names no Integration of any Workspace.
const missingIntegrationID = 987654

func idOf(id int) *int64 { v := int64(id); return &v }

func TestBroadcastTestSendGoesThroughTheBroadcastsOwnIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	own, byDefault := &testhelper.CapturingSender{}, &testhelper.CapturingSender{}
	via := perIntegration{fixtures.IntegrationAcmePostmarkID: own, fixtures.IntegrationAcmeDefaultID: byDefault}

	report, err := broadcastTestVia(env, via, idOf(fixtures.IntegrationAcmePostmarkID))

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, report.Outcome)
	sent := own.Messages()
	assert.Equal(t, []string{fixtures.OwnerJaneEmail}, testhelper.MailRecipients(sent), "the Test send is the mail the Broadcast will send")
	assert.Empty(t, byDefault.Messages())
}

func TestBroadcastTestSendWithoutAnIntegrationGoesThroughTheDefault(t *testing.T) {
	env := testhelper.Setup(t)
	own, byDefault := &testhelper.CapturingSender{}, &testhelper.CapturingSender{}
	via := perIntegration{fixtures.IntegrationAcmePostmarkID: own, fixtures.IntegrationAcmeDefaultID: byDefault}

	_, err := broadcastTestVia(env, via, nil)

	require.NoError(t, err)
	sent := byDefault.Messages()
	assert.Equal(t, []string{fixtures.OwnerJaneEmail}, testhelper.MailRecipients(sent))
	assert.Empty(t, own.Messages())
}

func TestBroadcastTestSendThroughATestInboxOfTheBroadcastIsCapturedWhateverTheDefaultIs(t *testing.T) {
	env := testhelper.Setup(t)
	kept := &keepingSender{}
	via := perIntegration{fixtures.IntegrationAcmePostmarkID: kept, fixtures.IntegrationAcmeDefaultID: env.CustomerMail}

	report, err := broadcastTestVia(env, via, idOf(fixtures.IntegrationAcmePostmarkID))

	require.NoError(t, err)
	assert.True(t, report.Captured)
	assert.Equal(t, []string{fixtures.OwnerJaneEmail}, testhelper.MailRecipients(kept.sent))
	assert.Empty(t, env.CustomerMail.Messages())
}

func TestBroadcastTestSendThroughARealIntegrationOfTheBroadcastIsNotCapturedWhateverTheDefaultIs(t *testing.T) {
	env := testhelper.Setup(t)
	kept := &keepingSender{}
	via := perIntegration{fixtures.IntegrationAcmePostmarkID: env.CustomerMail, fixtures.IntegrationAcmeDefaultID: kept}

	report, err := broadcastTestVia(env, via, idOf(fixtures.IntegrationAcmePostmarkID))

	require.NoError(t, err)
	assert.False(t, report.Captured)
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []string{fixtures.OwnerJaneEmail}, testhelper.MailRecipients(sent))
	assert.Empty(t, kept.sent, "the default Test inbox does not take the Test send of another Integration")
}

func TestBroadcastTestSendOfAnIntegrationThatCannotSendIsHeldNotSentThroughTheDefault(t *testing.T) {
	cases := map[string]*int64{
		"disabled": idOf(fixtures.IntegrationAcmeSesID),
		"archived": idOf(fixtures.IntegrationAcmeArchivedID),
		"unknown":  idOf(missingIntegrationID),
	}
	for name, id := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			via := perIntegration{fixtures.IntegrationAcmeDefaultID: env.CustomerMail}

			_, err := broadcastTestVia(env, via, id)

			require.ErrorIs(t, err, outboundmessages.ErrHeld)
			require.ErrorContains(t, err, "no sender of the channel can send: the one named is disabled, archived or of another channel, or the channel has no default")
			assert.Empty(t, env.CustomerMail.Messages())
			assert.Empty(t, env.SystemMail.Messages())
		})
	}
}

func TestBroadcastTestSendWithoutAVerifiedDomainKeepsTheSystemSenderForARealIntegrationOfTheBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	via := perIntegration{fixtures.IntegrationGlobexID: env.CustomerMail}
	own := idOf(fixtures.IntegrationGlobexID)

	report, err := globexBroadcastTestVia(env, fixtures.OwnerJaneEmail, via, own)
	require.NoError(t, err)
	assert.False(t, report.Captured)
	notices := env.SystemMail.Messages()
	assert.Equal(t, []string{fixtures.OwnerJaneEmail}, testhelper.MailRecipients(notices))
	assert.Empty(t, env.CustomerMail.Messages())

	_, err = globexBroadcastTestVia(env, "stranger@example.com", via, own)
	require.ErrorIs(t, err, outboundmessages.ErrTestRefused, "only the asker's own address")
	require.ErrorContains(t, err, outboundmessages.RefuseDetail(outboundmessages.RefuseOtherRecipient).In(i18n.English))
}

func TestBroadcastTestSendWithoutAVerifiedDomainIsCapturedByATestInboxOfTheBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	kept := &keepingSender{}
	via := perIntegration{fixtures.IntegrationGlobexInboxID: kept}

	report, err := globexBroadcastTestVia(env, "someone-else@example.com", via, idOf(fixtures.IntegrationGlobexInboxID))

	require.NoError(t, err)
	assert.True(t, report.Captured)
	assert.Equal(t, []string{"someone-else@example.com"}, testhelper.MailRecipients(kept.sent), "to the address named, not only the asker's")
	assert.Empty(t, env.SystemMail.Messages())
}

func TestBroadcastTestSendWithoutAVerifiedDomainDoesNotFallBackToTheSystemSenderForAnIntegrationThatCannotSend(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := globexBroadcastTestVia(env, fixtures.OwnerJaneEmail, perIntegration{}, idOf(missingIntegrationID))

	require.ErrorIs(t, err, outboundmessages.ErrHeld)
	require.ErrorContains(t, err, "no sender of the channel can send: the one named is disabled, archived or of another channel, or the channel has no default")
	assert.Empty(t, env.SystemMail.Messages())
}

// A provider of the Workspace's own that does not take the Test send (here a host that does not
// resolve) is the author's to fix: the Test send is refused, in words that do not name the network,
// and the cause stays in the error for the log.
func TestBroadcastTestSendItsIntegrationsProviderDoesNotTakeIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	own := &testhelper.CapturingSender{}
	unreachable := errors.New("smtp: dial: lookup smtp.example.com: no such host")
	own.SetErr(unreachable)

	_, err := broadcastTestVia(env, perIntegration{fixtures.IntegrationAcmePostmarkID: own}, idOf(fixtures.IntegrationAcmePostmarkID))

	require.ErrorIs(t, err, outboundmessages.ErrTestRefused)
	require.ErrorIs(t, err, unreachable)
	shown, ok := validation.Shown(err)
	assert.True(t, ok)
	assert.Equal(t, "the test send was not sent: the sender's provider did not accept it: check the sender's settings and try again", shown)
}

// A System sender that fails is the Instance's fault, not the author's: the error is no refusal.
func TestBroadcastTestSendTheSystemSenderFailsIsNoRefusal(t *testing.T) {
	env := testhelper.Setup(t)
	down := errors.New("system smtp is down")
	env.SystemMail.SetErr(down)
	via := perIntegration{fixtures.IntegrationGlobexID: &testhelper.CapturingSender{}}

	_, err := globexBroadcastTestVia(env, fixtures.OwnerJaneEmail, via, idOf(fixtures.IntegrationGlobexID))

	require.ErrorIs(t, err, down)
	assert.NotErrorIs(t, err, outboundmessages.ErrTestRefused)
}
