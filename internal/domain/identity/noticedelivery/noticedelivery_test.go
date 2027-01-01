package noticedelivery_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Notices are read the way their recipient reads them: an event is published as its producer
// publishes it, and env.SystemMail works the Notices' consumer and the sends before a read.

// publish publishes ev in a transaction of its own, as a request that changes no state does.
func publish(t *testing.T, env *testhelper.TestEnv, ev events.DomainEvent) {
	t.Helper()
	require.NoError(t, env.Bus.Publish(t.Context(), ev))
}

// A link request that is delivered mails the address the page its link opens, with a token minted
// for the User; each request opens its own page.
func TestALinkRequestMailsItsLink(t *testing.T) {
	cases := map[string]struct {
		userID      int64
		email, page string
	}{
		identityevents.NameUserPasswordResetRequested: {fixtures.OwnerJohnID, fixtures.OwnerJohnEmail, "/reset-password?token="},
		identityevents.NameUserVerificationRequested:  {fixtures.FreshUnverifiedUserID, fixtures.FreshUnverifiedUserEmail, "/verify-email?token="},
		identityevents.NameUserEmailChangeRequested:   {fixtures.OwnerJohnID, "john.new@example.com", "/confirm-email-change?token="},
		// Only a User with no password confirms a deletion with a link (ADR 0050).
		identityevents.NameUserDeletionRequested: {fixtures.ProviderOnlyPiaID, fixtures.ProviderOnlyPiaEmail, "/delete-account?token="},
	}
	for action, c := range cases {
		t.Run(action, func(t *testing.T) {
			env := testhelper.Setup(t)

			publish(t, env, &identityevents.LinkRequested{Action: action, UserID: c.userID, Email: c.email, Deliver: true})

			msgs := env.SystemMail.Messages()
			to := testhelper.MailRecipients(msgs)
			require.Equal(t, []string{c.email}, to)
			assert.Contains(t, msgs[0].Text, env.AppURL+c.page)
		})
	}
}

// A request published only so that every request does the same work (an unknown address, a spent
// budget) mails nothing, and neither does one for a User gone since.
func TestALinkRequestThatIsNotDeliveredMailsNothing(t *testing.T) {
	env := testhelper.Setup(t)

	publish(t, env, &identityevents.LinkRequested{Action: identityevents.NameUserPasswordResetRequested, UserID: fixtures.OwnerJohnID, Email: fixtures.OwnerJohnEmail})
	publish(t, env, &identityevents.LinkRequested{Action: identityevents.NameUserPasswordResetRequested, Email: "nobody@example.com", Deliver: true})
	publish(t, env, &identityevents.LinkRequested{Action: identityevents.NameUserPasswordResetRequested, UserID: 999999, Email: "gone@example.com", Deliver: true})

	assert.Empty(t, env.SystemMail.Messages())
}

// The Taken-address notice (ADR 0031) carries no token: only the sign-in and the forgot-password
// pages, so it can never be a way into the account.
func TestTheTakenAddressNoticeCarriesNoToken(t *testing.T) {
	env := testhelper.Setup(t)

	publish(t, env, &identityevents.AddressClaimed{Email: fixtures.OwnerJohnEmail, Deliver: true})
	publish(t, env, &identityevents.AddressClaimed{Email: fixtures.OwnerJaneEmail})

	msgs := env.SystemMail.Messages()
	to := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, to, "only the delivered claim is mailed")
	assert.NotContains(t, msgs[0].Text, "token")
	assert.Contains(t, msgs[0].Text, pagelinks.SignIn().On(origin.Origin(env.AppURL)))
	assert.Contains(t, msgs[0].Text, pagelinks.ForgotPassword().On(origin.Origin(env.AppURL)))
}

// A completed Sign-up is welcomed by name, and by a greeting of its own without one.
func TestACompletedSignUpIsWelcomed(t *testing.T) {
	env := testhelper.Setup(t)

	publish(t, env, &identityevents.UserSignedUp{UserID: fixtures.OwnerJohnID, Email: fixtures.OwnerJohnEmail, Name: "Wendy"})
	publish(t, env, &identityevents.UserSignedUp{UserID: fixtures.OwnerJaneID, Email: fixtures.OwnerJaneEmail})

	msgs := env.SystemMail.Messages()
	to := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{fixtures.OwnerJohnEmail, fixtures.OwnerJaneEmail}, to)
	assert.Contains(t, msgs[0].Text, "Wendy")
	assert.Contains(t, msgs[1].Text, i18n.T(i18n.EmailWelcomeGreetingFallback, nil))
}

// A Second factor reset tells the owner of the account what is gone, that every session ended and
// what to do if they did not expect it (ADR 0177). It carries no link, so it is no way in.
func TestASecondFactorResetIsMailedToTheMember(t *testing.T) {
	env := testhelper.Setup(t)

	publish(t, env, &identityevents.SecondFactorReset{UserID: fixtures.SecondFactorSamID, Email: fixtures.SecondFactorSamEmail})

	msgs := env.SystemMail.Messages()
	to := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{fixtures.SecondFactorSamEmail}, to)
	assert.Equal(t, "The two-factor authentication of your Sphericon account was reset", msgs[0].Subject)
	assert.Contains(t, msgs[0].Text, "your authenticator app, your recovery codes and your passkeys no longer work")
	assert.Contains(t, msgs[0].Text, "every session of yours has ended")
	assert.Contains(t, msgs[0].Text, "If you did not expect this, contact an administrator")
	assert.NotContains(t, msgs[0].Text, "http")
}

// An Invitation mails its link, naming the Workspace and the inviter; an inviter gone since is
// "Someone".
func TestAnInvitationMailsItsLink(t *testing.T) {
	env := testhelper.Setup(t)

	publish(t, env, &identityevents.InvitationCreated{WorkspaceID: fixtures.AcmeID, InvitationID: 1, Email: "i@example.com", Token: "tok-1", InvitedBy: fixtures.OwnerJohnID})
	publish(t, env, &identityevents.InvitationCreated{WorkspaceID: fixtures.AcmeID, InvitationID: 2, Email: "j@example.com", Token: "tok-2", InvitedBy: 999999})

	msgs := env.SystemMail.Messages()
	to := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{"i@example.com", "j@example.com"}, to)
	john := env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID)
	assert.Equal(t, "You're invited to Acme on sphericon", msgs[0].Subject)
	assert.Contains(t, msgs[0].Text, john.Name+" invited you")
	assert.Contains(t, msgs[0].Text, pagelinks.InvitationsToken("tok-1").On(origin.Origin(env.AppURL)))
	assert.Contains(t, msgs[1].Text, "Someone invited you")
}

// support is the Instance's support contact a suspended Workspace's owners appeal to.
const support = "support@sphericon.test"

// The owners are told that sending is frozen, why, who did it and where to appeal, through the
// platform's System sender, which keeps working while the Workspace itself is suspended (ADR
// 0007, 0015); the notice is recorded on the Workspace.
func TestASuspensionTellsTheOwners(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.SupportEmail = support }))

	// test writes: the suspension is the operation under test: it must tell the Owners
	_, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.AcmeID, suspension.SuspendInput{By: suspension.System, Reason: "complaint rate above 0.3%"})
	require.NoError(t, err)

	msgs := env.SystemMail.Messages()
	to := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, to, "the workspace owner")
	assert.Contains(t, msgs[0].Subject, "Acme")
	assert.Contains(t, msgs[0].Text, "complaint rate above 0.3%", "the reason is stated")
	assert.Contains(t, msgs[0].Text, "automated abuse detection", "who set it is stated")
	assert.Contains(t, msgs[0].Text, support)
	standing := env.DB.WorkspaceStanding.Query().Where(workspacestanding.WorkspaceID(fixtures.AcmeID)).OnlyX(t.Context())
	assert.NotNil(t, standing.AbuseFreezeNotifiedAt, "the notice is recorded")
}

// A Staff member or the CLI appears to the owners as "Sphericon staff"; the Staff member's real id
// never leaves the platform.
func TestASuspensionNamesStaffForStaffAndCLI(t *testing.T) {
	for name, by := range map[string]suspension.Actor{"staff": suspension.StaffMember(4242), "cli": suspension.CLI} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			// test writes: the suspension is the operation under test: it must name Staff or the CLI
			_, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.AcmeID, suspension.SuspendInput{By: by, Reason: "abuse report"})
			require.NoError(t, err)

			msgs := env.SystemMail.Messages()
			to := testhelper.MailRecipients(msgs)
			require.Equal(t, []string{fixtures.OwnerJohnEmail}, to)
			assert.Contains(t, msgs[0].Text, "Set by: Sphericon staff")
			assert.NotContains(t, msgs[0].Text, "4242")
		})
	}
}

// A Workspace suspended by the abuse detector names the system as the actor, one suspended from
// the command line Sphericon staff.
func TestASuspensionNoticeNamesSystemOrSphericonStaffAsTheActor(t *testing.T) {
	for name, tc := range map[string]struct {
		id    int64
		owner string
		key   i18n.ID
	}{
		"system": {fixtures.NakatomiID, fixtures.NakatomiOwnerHollyEmail, i18n.EmailWorkspaceSuspendedActorSystem},
		"cli":    {fixtures.SiriusID, fixtures.SiriusOwnerOrionEmail, i18n.EmailWorkspaceSuspendedActorStaff},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			publish(t, env, &identityevents.WorkspaceSuspended{WorkspaceID: tc.id})

			msgs := env.SystemMail.Messages()
			to := testhelper.MailRecipients(msgs)
			require.Equal(t, []string{tc.owner}, to)
			assert.Contains(t, msgs[0].Text, i18n.T(tc.key, nil))
		})
	}
}

// A suspension lifted before its notice is handled tells nobody. Fixture: Thawing, suspended by Staff,
// which has an Owner to tell.
func TestALiftedSuspensionTellsNobody(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the lift is the operation under test: it must tell nobody, and neither must the notice of the suspension it lifted, handled after it
	_, err := testhelper.Module[*suspension.Suspender](env).Unsuspend(t.Context(), fixtures.ThawingID, suspension.CLI)
	require.NoError(t, err)
	publish(t, env, &identityevents.WorkspaceSuspended{WorkspaceID: fixtures.ThawingID})

	assert.Empty(t, env.SystemMail.Messages())
}

// A current Tracking host that fell back to an earlier state tells the Workspace's Owners what it
// must point at again.
func TestARegressedTrackingHostTellsTheOwners(t *testing.T) {
	env := testhelper.Setup(t)

	publish(t, env, &sendingevents.TrackingDomainChanged{
		WorkspaceID: fixtures.AcmeID, TrackingDomainID: fixtures.TrackingDomainAcmeID, Host: fixtures.TrackingDomainAcmeHost,
		From: "serving", To: "pending", Regressed: true,
	})

	msgs := env.SystemMail.Messages()
	to := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, to, "the workspace owner")
	assert.Contains(t, msgs[0].Subject, fixtures.TrackingDomainAcmeHost)
}

// Any other move of a Tracking host (one that progressed, or a host not in use) calls for no
// Notice: Notice delivery issues none for it, and its consumer is not handed it.
func TestATrackingHostThatDidNotFallBackTellsNobody(t *testing.T) {
	env := testhelper.Setup(t)
	progressed := &sendingevents.TrackingDomainChanged{
		WorkspaceID: fixtures.AcmeID, TrackingDomainID: fixtures.TrackingDomainAcmeID, Host: fixtures.TrackingDomainAcmeHost,
		From: "pending", To: "serving",
	}

	calls := noticedelivery.CallsForNotices(progressed)
	var issued []noticedelivery.Notice
	err := testhelper.Module[*noticedelivery.Module](env).Issue(t.Context(), progressed, func(_ context.Context, _ events.InTx, notices []noticedelivery.Notice) error {
		issued = notices
		return nil
	})
	publish(t, env, progressed)

	assert.False(t, calls)
	require.NoError(t, err)
	assert.Empty(t, issued)
	assert.Empty(t, env.SystemMail.Messages())
}

// The notice of a Webhook endpoint the delivery disabled for persistent failure states the
// failures and the window its event carries, as they were when the endpoint was disabled.
func TestADisabledEndpointNoticeStatesTheFailuresAndTheWindowOfItsEvent(t *testing.T) {
	env := testhelper.Setup(t)

	publish(t, env, &orchestrationevents.WebhookEndpointDisabled{
		WorkspaceID: fixtures.AcmeID, EndpointID: fixtures.WebhookCodebasicsID, Origin: "https://hooks.example.com",
		Reason: orchestrationevents.WebhookDisabledPersistentFailure, Failures: 7, Window: 45 * time.Minute,
	})

	msgs := env.SystemMail.Messages()
	to := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, to)
	assert.Contains(t, msgs[0].Text, "https://hooks.example.com")
	assert.Contains(t, msgs[0].Text, "at least 7 in a row over more than 45m0s")
}

// A version 1 event still queued carries no failures and no window: its notice is sent without
// them rather than with zeros.
func TestADisabledEndpointNoticeOfAVersion1EventIsSentWithoutTheNumbers(t *testing.T) {
	env := testhelper.Setup(t)

	publish(t, env, &orchestrationevents.WebhookEndpointDisabled{
		WorkspaceID: fixtures.AcmeID, EndpointID: fixtures.WebhookCodebasicsID, Origin: "https://hooks.example.com",
		Reason: orchestrationevents.WebhookDisabledPersistentFailure,
	})

	msgs := env.SystemMail.Messages()
	to := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, to)
	assert.Contains(t, msgs[0].Text, "Deliveries kept failing.")
	assert.NotContains(t, msgs[0].Text, "in a row")
	assert.NotContains(t, msgs[0].Text, "0s")
	assert.NotContains(t, msgs[0].Text, "<no value>")
}

// The mail of a Tracking host that fell back names its states in the words of the frontend, in the
// Instance's language, not by their codes.
func TestARegressedTrackingHostsMailNamesItsStatesInWords(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))

	publish(t, env, &sendingevents.TrackingDomainChanged{
		WorkspaceID: fixtures.AcmeID, TrackingDomainID: fixtures.TrackingDomainAcmeID, Host: fixtures.TrackingDomainAcmeHost,
		From: "serving", To: "dns_verified", Regressed: true,
	})

	msgs := env.SystemMail.Messages()
	to := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, to, "the workspace owner")
	serving := i18n.TIn(i18n.Spanish, i18n.ReasonsTrackingStateServing, nil)
	verified := i18n.TIn(i18n.Spanish, i18n.ReasonsTrackingStateDnsVerified, nil)
	body := i18n.TIn(i18n.Spanish, i18n.EmailTrackingDomainRegressedBody, map[string]any{
		"Host": fixtures.TrackingDomainAcmeHost, "From": serving, "To": verified, "Target": "",
	})
	change, _, found := strings.Cut(body, ":")
	require.True(t, found, body)
	assert.Contains(t, msgs[0].Text, change)
}
