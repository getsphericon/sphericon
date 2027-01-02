package app_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The tests here run the started app, its job workers over commits of their own, and read the mail an
// SMTP relay accepted from it. What a message holds and whom a send skips have tests of their own
// below the app.

// mailWait bounds the wait for a message that goes through the job queue.
const mailWait = time.Minute

// pollEvery keeps the reads of a wait under the API's rate limit.
const pollEvery = 500 * time.Millisecond

// loopbackSMTP lets the SMTP adapter reach a relay that listens on a loopback port.
func loopbackSMTP(t *testing.T) {
	t.Helper()
	t.Setenv("SPHERICON_PROVIDER_OPTIONS", `{"smtp":{"allowPrivateHosts":true}}`)
}

// mailTo waits for the relay's first message to address.
func mailTo(t *testing.T, relay *testhelper.MailSink, address string) testhelper.SunkMail {
	t.Helper()
	require.Eventually(t, func() bool { return len(relay.To(address)) > 0 }, mailWait, 20*time.Millisecond, "no mail to %s", address)
	return relay.To(address)[0]
}

// started starts the app and closes it with the test.
func started(t *testing.T, a *app.App) {
	t.Helper()
	require.NoError(t, a.Start(context.WithoutCancel(t.Context())))
	t.Cleanup(func() { cleanup.Report("close the app", a.Close(closeCtx(t))) })
}

// sendNow schedules the draft for now and waits until it reads as sent.
func sendNow(t *testing.T, client *externalapi.Client, broadcastID int64) {
	t.Helper()
	ctx := t.Context()
	id := testhelper.EID[externalapi.EntityID](broadcastID)
	draft, err := client.EmailBroadcastsGet(ctx, externalapi.EmailBroadcastsGetParams{BroadcastID: id})
	require.NoError(t, err)
	now := externalapi.NewMomentScheduleInputBroadcastScheduleInputSum(externalapi.MomentScheduleInput{
		Kind: externalapi.MomentScheduleInputKindMoment, At: externalapi.Timestamp(time.Now()),
	})
	// test writes: the send is what the relay and the next Broadcast's recipients are read for
	_, err = client.EmailBroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: externalapi.BroadcastScheduleInput{OneOf: now}},
		externalapi.EmailBroadcastsScheduleParams{BroadcastID: id, IfMatch: draft.ETag})
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		read, err := client.EmailBroadcastsGet(ctx, externalapi.EmailBroadcastsGetParams{BroadcastID: id})
		return err == nil && read.Response.SendState == externalapi.BroadcastSendStateSent
	}, mailWait, pollEvery, "the Broadcast never read as sent")
}

// A mail client posts to the unsubscribe address the delivered message carries: the next Broadcast
// reaches the others and not that person. The address is read from the footer: the List-Unsubscribe
// header, which carries the same one, is written for an https app only.
func TestTheUnsubscribeAddressOfADeliveredBroadcastStopsTheNextOne(t *testing.T) {
	relay := testhelper.NewMailSink(t)
	loopbackSMTP(t)
	a, _ := lifecycleApp(t)
	started(t, a)
	client := externalClient(t, a)
	ctx := t.Context()
	// test writes: the relay listens on a port of this run, which no fixture row can name
	_, err := client.ConnectionsCreate(ctx, &externalapi.CreateConnectionInput{
		Name: "relay", ProviderID: "smtp", Authorization: testhelper.ExternalAccess(relay.Account(), nil),
		Sender: externalapi.NewOptFirstSenderInput(externalapi.FirstSenderInput{
			Name: "relay", IsDefault: externalapi.NewOptBool(true),
			Config: externalapi.FirstSenderConfigInput{OneOf: externalapi.NewFirstSenderGenericConfigFirstSenderConfigInputSum(externalapi.FirstSenderGenericConfig{
				Kind: externalapi.FirstSenderGenericConfigKindGeneric, ProviderID: "smtp", Channel: externalapi.IntegrationChannelEmail,
				Values: externalapi.SenderValues{"from": "hello@codebasics.dev"},
			})},
		}),
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)

	sendNow(t, client, fixtures.BroadcastDraftID)
	delivered := mailTo(t, relay, fixtures.ContactAliceEmail)
	mailTo(t, relay, fixtures.ContactLiamEmail)
	address := testhelper.LinkTo(t, delivered.HTML, paths.UnsubscribeEndpoint.Link(""))
	assert.Contains(t, delivered.HTML, "Lorem ipsum learning content.")
	assert.Contains(t, delivered.Text, "Lorem ipsum learning content.")

	// test writes: the request a mail client makes is the operation under test
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address.String(), http.NoBody)
	require.NoError(t, err)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	require.Equal(t, http.StatusNoContent, res.StatusCode)
	sendNow(t, client, fixtures.BroadcastAuthoredID)

	assert.Equal(t, []string{delivered.Header.Get("Subject")}, subjects(relay.To(fixtures.ContactAliceEmail)))
	assert.Equal(t, []string{delivered.Header.Get("Subject"), "What is new at CodeBasics"}, subjects(relay.To(fixtures.ContactLiamEmail)))
}

// subjects is the Subject of each message, in order.
func subjects(mails []testhelper.SunkMail) []string {
	return lo.Map(mails, func(m testhelper.SunkMail, _ int) string { return m.Header.Get("Subject") })
}

// signedOut is the security source of a visitor with no session.
type signedOut struct{}

func (signedOut) APIKeyAuth(context.Context, siteapi.OperationName) (siteapi.APIKeyAuth, error) {
	return siteapi.APIKeyAuth{}, ogenerrors.ErrSkipClientSecurity
}

// A person signs up, and the link of the mail the relay got verifies their address.
func TestASignUpIsVerifiedByTheLinkTheSystemSenderMailed(t *testing.T) {
	relay := testhelper.NewMailSink(t)
	saasMode(t)
	loopbackSMTP(t)
	t.Setenv("SPHERICON_SYSTEM_EMAIL_CREDENTIALS", relay.AccountJSON(t))
	t.Setenv("SPHERICON_SYSTEM_EMAIL_FROM", "noreply@system.example.com")
	a, _ := lifecycleApp(t, app.WithEdition(staffEdition))
	serveOn(t, a.Internal)
	started(t, a)
	visitor, err := siteapi.NewClient(applink.At(paths.Site).On(a.Config.AppURL), signedOut{})
	require.NoError(t, err)
	const email = "founder@codebasics.dev"

	// test writes: the Sign-up is the operation under test
	_, err = visitor.SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Founder", Email: email, Password: siteapi.NewOptString("correct horse battery staple"), SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)
	mailed := mailTo(t, relay, email)
	page := testhelper.TextLinkTo(t, mailed.Text, pagelinks.VerifyEmail())
	// test writes: following the mailed link is the operation under test
	verified, err := visitor.SiteAuthEmailVerificationsCreate(t.Context(), &siteapi.SiteVerifyEmailInput{
		Token: page.Query().Get("token"), Password: siteapi.NewOptString("correct horse battery staple"), SignupItems: testhelper.RequiredSignupAnswers(),
	}, siteapi.SiteAuthEmailVerificationsCreateParams{})
	require.NoError(t, err)

	assert.NotEmpty(t, verified.SetCookie, "the verified person is signed in")
	assert.Contains(t, mailed.Header.Get("From"), "noreply@system.example.com")
}
