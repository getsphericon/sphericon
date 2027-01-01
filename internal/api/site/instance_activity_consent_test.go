package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// A User's consent to the operator's mailings on their Contact (ADR 0231). OperatorNews is the
// Sign-up item the fixtures mark for it.

func activityStaff(t *testing.T, env *testhelper.TestEnv) *staffapi.Client {
	t.Helper()
	session := env.StaffSessionFor(t, fixtures.StaffEnrolledEmail)
	return env.StaffWithToken(t, session.Value)
}

func acceptingMailings() siteapi.SiteSignupItemAnswer {
	return siteapi.SiteSignupItemAnswer{
		Key: siteapi.SignupItemKey(fixtures.OperatorNewsKey), Version: fixtures.OperatorNewsCurrentNumber,
		Accepted: siteapi.NewOptBool(true),
	}
}

// signUpAgreeing signs up from browser as signUpLink does, with the mailings item ticked, and returns
// the link's token. Following the link in the same browser keeps the answers given here.
func signUpAgreeing(t *testing.T, env *testhelper.TestEnv, browser *siteapi.Client, name, email string) string {
	t.Helper()
	// test writes: the sign-up is the operation under test: every caller asserts the consent it leads to
	_, err := browser.SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: siteapi.UserName(name), Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString(formPassword),
		SignupItems: append(testhelper.RequiredSignupAnswers(), acceptingMailings()),
	})
	require.NoError(t, err)
	body := lastSystemEmail(t, env)
	return tokenFromEmail(t, body)
}

// verifyAgreeing signs up a User who agreed and proves the address.
func verifyAgreeing(t *testing.T, env *testhelper.TestEnv, name, email string) {
	t.Helper()
	browser := env.SiteBrowser(t)
	verifyIn(t, browser, signUpAgreeing(t, env, browser, name, email), "")
}

// changeMailingsConsent gives or withdraws the consent in account settings, and runs what follows it.
func changeMailingsConsent(t *testing.T, env *testhelper.TestEnv, user *siteapi.Client, accepted bool) {
	t.Helper()
	key := siteapi.SignupItemKey(fixtures.OperatorNewsKey)
	answers := map[bool]func() error{
		true: func() error {
			// test writes: the consent given in account settings is the operation under test: every caller asserts what the Contact takes of it
			_, err := user.SiteOptionalConsentsAccept(t.Context(), &siteapi.SiteOptionalConsentAcceptance{Version: fixtures.OperatorNewsCurrentNumber},
				siteapi.SiteOptionalConsentsAcceptParams{Key: key})
			return err
		},
		false: func() error {
			// test writes: the consent taken back in account settings is the operation under test: every caller asserts what the Contact takes of it
			_, err := user.SiteOptionalConsentsWithdraw(t.Context(), &siteapi.SiteOptionalConsentWithdrawal{Version: fixtures.OperatorNewsCurrentNumber},
				siteapi.SiteOptionalConsentsWithdrawParams{Key: key})
			return err
		},
	}
	err := answers[accepted]()
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityContactArgs{})
}

// emailState is whether the Contact may receive marketing by email, as Send eligibility decides it.
func emailState(t *testing.T, env *testhelper.TestEnv, contactID int64) eligibility.State {
	t.Helper()
	c := storedContact(t, env, contactID)
	states, err := eligibility.New().States(t.Context(), scoped.New(env.DB, c.WorkspaceID), []*ent.Contact{c})
	require.NoError(t, err)
	return states[c.ID][channels.Email]
}

// provedContact is the Contact the proof of the address wrote in the Activity Workspace.
func provedContact(t *testing.T, env *testhelper.TestEnv, address string) int64 {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
	return userContact(t, env, fixtures.ActivityDestinationID, userByEmail(t, env, address).ID).ID
}

// proveAgreeing signs up a User who agreed, proves the address, and returns their Contact.
func proveAgreeing(t *testing.T, env *testhelper.TestEnv, address string) int64 {
	t.Helper()
	verifyAgreeing(t, env, "Agreeing User", address)
	return provedContact(t, env, address)
}

// request sequence: the acceptance is the whole path: an Automation published on the proof, then two Sign-ups.
func TestAnAutomationOnEmailConfirmedMailsAUserWhoAgreedAndNotOneWhoDidNot(t *testing.T) {
	// A send step takes its fence on a second connection, which a test's transaction has not.
	env := testhelper.Setup(t, testhelper.Committed())
	// test writes: the Workspace that hears the fact is the one with the Automation under test
	testhelper.SetActivityDestination(t, activityStaff(t, env), fixtures.AcmeID)
	author := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	draft, err := author.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
		Name: "Welcome our users", PublicName: siteapi.NewOptName("Product news"), Trigger: testhelper.SiteTrigger("instance_activity.email_confirmed"),
		Steps: testhelper.SitePathEdit(fakeAutomationEmailStep(gofakeit.New(1))),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	_, err = author.SiteAutomationsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: workspaceID, AutomationID: draft.ID})
	require.NoError(t, err)
	const agreed, silent = "agreed@example.com", "silent@example.com"

	verifyAgreeing(t, env, "Agreed User", agreed)
	signUpAndVerify(t, env, "Silent User", silent, formPassword)
	// The facts also queue deliveries to fixture Webhook endpoints, which reach no host here.
	env.TryPerformEnqueuedJobs(t)

	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.Equal(t, []string{agreed}, recipients)
}

// request sequence: the answers a person gives one after another are the rule.
func TestTakingTheConsentBackUnsubscribesTheContactAndAgreeingAgainReturnsIt(t *testing.T) {
	env := testhelper.Setup(t)
	const address = "changes-their-mind@example.com"
	id := proveAgreeing(t, env, address)
	user := env.SiteActor(t, address)
	agreed := emailState(t, env, id)
	consented := wordingsOf(t, env, address)

	changeMailingsConsent(t, env, user, false)
	withdrawn := emailState(t, env, id)
	afterWithdrawal := wordingsOf(t, env, address)
	changeMailingsConsent(t, env, user, true)
	again := emailState(t, env, id)
	consentedAgain := wordingsOf(t, env, address)

	news := []string{string(currentNewsLine)}
	assert.Equal(t, eligibility.StateMayReceive, agreed)
	assert.Equal(t, news, consented)
	assert.Equal(t, eligibility.StateOptedOut, withdrawn)
	assert.Empty(t, afterWithdrawal)
	assert.Equal(t, eligibility.StateMayReceive, again)
	assert.Equal(t, news, consentedAgain)
}

// request sequence: the consent is stored by the Sign-up and the proof that follows it.
func TestTheConfirmationKeepsTheLineAndWhereTheConsentCameFrom(t *testing.T) {
	env := testhelper.Setup(t)
	const address = "history@example.com"

	id := proveAgreeing(t, env, address)

	rows := confirmationsOf(t, env, fixtures.ActivityDestinationID, address)
	kept := lo.Map(rows, func(c *ent.Confirmation, _ int) []any { return []any{c.ContactID, c.Wording, c.Source} })
	assert.Equal(t, [][]any{{new(id), new(string(currentNewsLine)), new("Sign-up item operator-news (sign_up_form)")}}, kept)
}

func TestASubscriberWhoLeavesTheItemUntickedStaysSubscribed(t *testing.T) {
	env := testhelper.Setup(t)

	proveSignUp(t, env, fixtures.ActivitySignerID)

	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
	optOuts := optOutsOf(t, env, fixtures.ActivitySignerEmail)
	assert.Empty(t, optOuts)
	consented := wordingsOf(t, env, fixtures.ActivitySignerEmail)
	assert.Empty(t, consented)
	state := emailState(t, env, fixtures.ContactActivitySignerID)
	assert.Equal(t, eligibility.StateMayReceive, state)
}

// requireOptedOut checks that the address of the Contact is opted out of everything by the one opt-out
// that names the Contact, and receives no marketing.
func requireOptedOut(t *testing.T, env *testhelper.TestEnv, contactID int64, address string) {
	t.Helper()
	optOuts := optOutsOf(t, env, address)
	assert.Equal(t, outOfEverything(contactID), optOuts)
	requireNoMarketing(t, env, contactID, address)
}

// requireNoMarketing checks that the address of the Contact holds no Confirmation and is opted out.
func requireNoMarketing(t *testing.T, env *testhelper.TestEnv, contactID int64, address string) {
	t.Helper()
	consented := wordingsOf(t, env, address)
	assert.Empty(t, consented)
	state := emailState(t, env, contactID)
	assert.Equal(t, eligibility.StateOptedOut, state)
}

// wordingsOf are the wordings of the Confirmations of the address in the Activity Workspace.
func wordingsOf(t *testing.T, env *testhelper.TestEnv, address string) []string {
	t.Helper()
	return lo.Map(confirmationsOf(t, env, fixtures.ActivityDestinationID, address),
		func(c *ent.Confirmation, _ int) string { return lo.FromPtr(c.Wording) })
}

// request sequence: the opt-out that comes between the answer and what follows it is the rule.
func TestAPersonWhoUnsubscribedAfterAgreeingIsNotSubscribedAgainByALaterFact(t *testing.T) {
	const address = "left-later@example.com"
	unsubscribe := func(t *testing.T, env *testhelper.TestEnv) {
		t.Helper()
		external := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ActivityDestinationID, apitokens.ScopeContactsWrite))
		// test writes: the person's later opt-out is what the later fact must leave
		_, err := external.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
			Destination: address, SendingSource: testhelper.SendingSourceIn(sendingsource.Everything()),
		}, externalapi.UnsubscribesCreateParams{})
		require.NoError(t, err)
	}

	t.Run("after the proof", func(t *testing.T) {
		env := testhelper.Setup(t)
		id := proveAgreeing(t, env, address)
		unsubscribe(t, env)

		recordFactOf(t, env, userByEmail(t, env, address).ID)

		requireOptedOut(t, env, id, address)
	})

	t.Run("before the answer is recorded", func(t *testing.T) {
		env := testhelper.Setup(t)
		browser := env.SiteBrowser(t)
		token := signUpAgreeing(t, env, browser, "Left Early", address)
		unsubscribe(t, env)

		verifyIn(t, browser, token, "")
		id := provedContact(t, env, address)

		optOuts := optOutsOf(t, env, address)
		assert.Equal(t, outOfEverything(0), optOuts, "it was made while no Contact held the address")
		requireNoMarketing(t, env, id, address)
	})
}

// request sequence: the selection changes between the proof and the withdrawal.
func TestAfterAnotherWorkspaceIsSelectedTakingTheConsentBackUnsubscribesTheFormerOneToo(t *testing.T) {
	env := testhelper.Setup(t)
	const address = "moved@example.com"
	id := proveAgreeing(t, env, address)
	user := env.SiteActor(t, address)
	// test writes: the change of selection is part of what is under test: the withdrawal reaches the Workspace left behind
	testhelper.SetActivityDestination(t, activityStaff(t, env), fixtures.AcmeID)

	changeMailingsConsent(t, env, user, false)

	requireOptedOut(t, env, id, address)
	contacts := env.Unscoped.Contact.Query().Where(contact.UserID(userByEmail(t, env, address).ID)).AllX(t.Context())
	workspaces := lo.Map(contacts, func(c *ent.Contact, _ int) int64 { return c.WorkspaceID })
	assert.Equal(t, []int64{fixtures.ActivityDestinationID}, workspaces, "a change of the answer creates no Contact")
}

// request sequence: the consent is read after the Sign-up that would have given it.
func TestWithNoSignUpItemMarkedForMailingsNoConsentIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	const address = "unmarked@example.com"
	// test writes: the instance without a mailings item is the state under test
	_, err := testhelper.Module[*signupitems.Module](env).Update(t.Context(), fixtures.StaffEnrolledID,
		signupitems.UpdateInput{ID: fixtures.OperatorNewsID, MailingsConsent: new(false)})
	require.NoError(t, err)

	proveAgreeing(t, env, address)

	consented := wordingsOf(t, env, address)
	assert.Empty(t, consented)
	optOuts := optOutsOf(t, env, address)
	assert.Empty(t, optOuts)
}

// Ivy agreed as she accepted her Invitation, which proved no address (fixtures/signup_consent_records.yml).
func TestAnInvitedUserWhoAgreedIsRecordedAsConsentingOnceAPasswordResetProvesTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeJoinerResetForm(gofakeit.New(1), signinResetToken(t, env, fixtures.ActivityIvyID))

	err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

	require.NoError(t, err)
	followAccountChanges(t, env)
	optOuts := optOutsOf(t, env, fixtures.ActivityIvyEmail)
	assert.Empty(t, optOuts)
	consented := wordingsOf(t, env, fixtures.ActivityIvyEmail)
	assert.Equal(t, []string{string(currentNewsLine)}, consented)
}

// request sequence: the opt-out after the answers in settings is what the change of address must keep.
func TestAChangeOfAddressDoesNotSubscribeAgainAPersonWhoUnsubscribedAfterAgreeingInSettings(t *testing.T) {
	env := testhelper.Setup(t)
	external := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ActivityDestinationID, apitokens.ScopeContactsWrite))
	const address, next = "agreed-then-left@example.com", "agreed-then-moved@example.com"
	id := proveAgreeing(t, env, address)
	user := env.SiteActor(t, address)
	changeMailingsConsent(t, env, user, false)
	changeMailingsConsent(t, env, user, true)
	// test writes: the person's later opt-out is what the change of address must keep
	_, err := external.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Destination: address, SendingSource: testhelper.SendingSourceIn(sendingsource.Everything()),
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)

	confirmNewAddress(t, env, userByEmail(t, env, address).ID, next)
	followAccountChanges(t, env)

	requireOptedOut(t, env, id, next)
}
