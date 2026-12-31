package server_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// formOwner is an Owner who edits the On-site forms and the settings of one Workspace.
type formOwner struct {
	site      *siteapi.Client
	workspace siteapi.EntityID
}

func (o formOwner) form(id siteapi.EntityID) siteapi.SiteOnsiteFormsGetParams {
	return siteapi.SiteOnsiteFormsGetParams{WorkspaceID: o.workspace, OnsiteFormID: id}
}

// publish publishes the form on the revision it reads now.
func (o formOwner) publish(t *testing.T, id siteapi.EntityID) error {
	t.Helper()
	form, err := o.site.SiteOnsiteFormsGet(t.Context(), o.form(id))
	require.NoError(t, err)
	// test writes: the publication is the operation under test: every caller asserts what it opens or its refusal
	_, err = o.site.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: form.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: o.workspace, OnsiteFormID: id})
	return err
}

func (o formOwner) requireVerifiedAddress(t *testing.T, on bool) error {
	t.Helper()
	// test writes: the switch is the operation under test: every caller asserts what it changes or its refusal
	_, err := o.site.SiteWorkspacesSetVerifiedAddressRule(t.Context(), &siteapi.SiteSetVerifiedAddressRuleInput{RequireVerifiedAddress: on},
		siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: o.workspace})
	return err
}

func (o formOwner) requiresVerifiedAddress(t *testing.T) bool {
	t.Helper()
	rule, err := o.site.SiteWorkspacesGetVerifiedAddressRule(t.Context(), siteapi.SiteWorkspacesGetVerifiedAddressRuleParams{WorkspaceID: o.workspace})
	require.NoError(t, err)
	return rule.RequireVerifiedAddress
}

func (o formOwner) deactivate(t *testing.T, id siteapi.EntityID) {
	t.Helper()
	// test writes: only the API stops a live form
	_, err := o.site.SiteOnsiteFormsDeactivate(t.Context(), siteapi.SiteOnsiteFormsDeactivateParams{WorkspaceID: o.workspace, OnsiteFormID: id})
	require.NoError(t, err)
}

// edit replaces the draft of the form with content.
func (o formOwner) edit(t *testing.T, id siteapi.EntityID, content jx.Raw) {
	t.Helper()
	// test writes: the draft is what the publication under test makes live
	_, err := o.site.SiteOnsiteFormsUpdate(t.Context(), &siteapi.SiteOnsiteFormInput{
		Name:       "Edited",
		Definition: siteapi.SiteOnsiteFormDefinition{Content: content, Audience: siteapi.SiteOnsiteFormAudienceEveryone},
	}, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: o.workspace, OnsiteFormID: id})
	require.NoError(t, err)
}

func requireConfirmationEmailRefusal(t *testing.T, err error) {
	t.Helper()
	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.SiteErrorCodeConfirmationEmailRequired, refused.Code.Value)
}

// acmeForms is the Owner of Acme, which has no confirmation email, with its draft of an email form.
func acmeForms(t *testing.T, env *testhelper.TestEnv) (formOwner, siteapi.EntityID) {
	t.Helper()
	return formOwner{site: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)},
		testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormAcmeGraceID)
}

func messageDocument() jx.Raw {
	return testFormDocument(`{"type":"Heading","props":{"id":"headline","text":"Free shipping"}}`, "")
}

// The visitor reads one answer, whatever the Workspace knows of the address and whether the email goes
// out: a new address, a known one, one verified and confirmed already, a suppressed one and one at its
// limit (ADR 0428).
func TestAFormSendsTheConfirmationEmailAndAnswersEveryAddressAlike(t *testing.T) {
	env := testhelper.Setup(t)
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	version := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, form)
	const newAddress = "first-visit@example.com"
	mailed := []string{newAddress, fixtures.ContactSqConfirmerAliceEmail, fixtures.ContactSqConfirmerConfirmedEmail}
	silent := []string{fixtures.ContactSqConfirmerBouncedEmail, fixtures.ContactSqConfirmerRaeEmail}

	for _, address := range append(mailed, silent...) {
		response := submitFormAnswers(t, env, form, version, fixtures.SqConfirmerCollectKey, "filling-of-"+address, map[string]any{"email": address}, false)
		assert.Equal(t, http.StatusOK, response.Code, address)
		assert.JSONEq(t, `{"outcome":"accepted"}`, response.Body.String(), address)
	}

	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.ElementsMatch(t, mailed, recipients)
}

func TestAFormWithoutTheRuleSendsTheConfirmationEmailOnlyToAnAddressThatLeftEverything(t *testing.T) {
	env := testhelper.Setup(t)
	owner := formOwner{site: env.SiteActor(t, fixtures.SqOwnerEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)}
	err := owner.requireVerifiedAddress(t, false)
	require.NoError(t, err)
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	version := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, form)

	for _, address := range []string{"first-visit@example.com", fixtures.ContactSqConfirmerAliceEmail, fixtures.ContactSqConfirmerLeftEmail} {
		response := submitFormAnswers(t, env, form, version, fixtures.SqConfirmerCollectKey, "filling-of-"+address, map[string]any{"email": address}, false)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	}

	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.Equal(t, []string{fixtures.ContactSqConfirmerLeftEmail}, recipients)
}

// While the rule is on, a form that asks for an email is not published before the confirmation email is
// set up, and its review says so before the Publish. Set up, it is published.
func TestAFormThatAsksForAnEmailIsNotPublishedWithoutTheConfirmationEmail(t *testing.T) {
	env := testhelper.Setup(t)
	owner, form := acmeForms(t, env)
	err := owner.requireVerifiedAddress(t, true)
	require.NoError(t, err)

	_, reviewed := owner.site.SiteOnsiteFormsReview(t.Context(), siteapi.SiteOnsiteFormsReviewParams{WorkspaceID: owner.workspace, OnsiteFormID: form})
	refused := owner.publish(t, form)

	requireConfirmationEmailRefusal(t, reviewed)
	requireConfirmationEmailRefusal(t, refused)
	requireHiddenForm(t, env, form, "a refused form stays unpublished")
}

func TestAFormThatAsksForAnEmailIsPublishedOnceTheConfirmationEmailIsSetUp(t *testing.T) {
	env := testhelper.Setup(t)
	owner := formOwner{site: env.SiteActor(t, fixtures.SqOwnerEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)}
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	owner.edit(t, form, signupFormDocument(false, ""))
	before := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, form)

	err := owner.publish(t, form)
	require.NoError(t, err)

	after := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, form)
	assert.NotEmpty(t, after)
	assert.NotEqual(t, before, after)
}

// Every way to a live form is a Publish: a form that asks for no email goes live without the
// confirmation email, and neither the email field added to it later nor a stopped form started again
// passes.
func TestNoOtherPublishOpensAFormThatAsksForAnEmail(t *testing.T) {
	env := testhelper.Setup(t)
	owner, stopped := acmeForms(t, env)
	err := owner.publish(t, stopped)
	require.NoError(t, err)
	owner.deactivate(t, stopped)
	err = owner.requireVerifiedAddress(t, true)
	require.NoError(t, err, "a stopped form does not hold the switch")
	// test writes: a live form without an email field is the state the edit under test starts from
	message, err := owner.site.SiteOnsiteFormsCreate(t.Context(), &siteapi.SiteOnsiteFormCreateInput{
		Name:       "Free shipping",
		Format:     siteapi.NewOptSiteOnsiteFormFormat(siteapi.SiteOnsiteFormFormatBar),
		Definition: siteapi.SiteOnsiteFormDefinition{Content: messageDocument(), Audience: siteapi.SiteOnsiteFormAudienceEveryone},
	}, siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: owner.workspace})
	require.NoError(t, err)
	err = owner.publish(t, message.ID)
	require.NoError(t, err, "a form without an email field is not affected")
	live := displayedFormVersion(t, env, fixtures.AcmeCollectKey, message.ID)
	owner.edit(t, message.ID, signupFormDocument(false, ""))

	restarted := owner.publish(t, stopped)
	edited := owner.publish(t, message.ID)

	requireConfirmationEmailRefusal(t, restarted)
	requireConfirmationEmailRefusal(t, edited)
	kept := displayedFormVersion(t, env, fixtures.AcmeCollectKey, message.ID)
	assert.NotEmpty(t, live)
	assert.Equal(t, live, kept, "the version without the email field stays live")
	requireHiddenForm(t, env, stopped, "the stopped form stays stopped")
}

// The refusal names the form that holds the switch, and the switch turns once the form is stopped.
func TestTheVerifiedAddressRuleIsNotTurnedOnOverALiveFormWithoutTheConfirmationEmail(t *testing.T) {
	env := testhelper.Setup(t)
	owner, form := acmeForms(t, env)
	err := owner.publish(t, form)
	require.NoError(t, err)
	live, err := owner.site.SiteOnsiteFormsGet(t.Context(), owner.form(form))
	require.NoError(t, err)

	refused := owner.requireVerifiedAddress(t, true)

	requireConfirmationEmailRefusal(t, refused)
	answer := testhelper.SiteRefusal(t, refused, http.StatusConflict)
	on := owner.requiresVerifiedAddress(t)
	assert.Contains(t, answer.Form.Value, live.Name)
	assert.False(t, on)
}

// A form stopped while a visitor fills it still takes the answer for an hour. With the rule turned on
// meanwhile and no confirmation email set up, no click can bring the tracking permission the visitor
// gave, so it counts at once, except for an address that left everything.
func TestAFormKeepsThePermissionWhenNoConfirmationEmailCanAskForIt(t *testing.T) {
	env := testhelper.Setup(t)
	owner, form := acmeForms(t, env)
	err := owner.publish(t, form)
	require.NoError(t, err)
	version := displayedFormVersion(t, env, fixtures.AcmeCollectKey, form)
	owner.deactivate(t, form)
	err = owner.requireVerifiedAddress(t, true)
	require.NoError(t, err)
	const permitted, silent = "permitted@example.com", "not-permitted@example.com"

	for address, permission := range map[string]bool{permitted: true, silent: false, fixtures.ContactUnsubscribedEverythingEmail: true} {
		response := submitFormAnswers(t, env, form, version, fixtures.AcmeCollectKey, "filling-of-"+address,
			map[string]any{"email": address, "reviewedEmail": address, "permission": permission}, false)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		assert.JSONEq(t, `{"outcome":"accepted"}`, response.Body.String(), address)
	}

	grants := testhelper.Queued[*contactevents.EngagementTrackingGranted](t, env, systemevent.EmailEngagementTrackingGranted)
	granted := lo.Map(grants, func(grant *contactevents.EngagementTrackingGranted, _ int) string { return grant.Destination })
	assert.Equal(t, []string{permitted}, granted)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	assert.Empty(t, env.CustomerMail.Messages())
}
