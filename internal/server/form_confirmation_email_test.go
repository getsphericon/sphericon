package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	formsapi "github.com/getsphericon/sphericon/gen/forms"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// formOwner is an Owner who edits the On-site forms and the settings of one Workspace.
type formOwner struct {
	site      *siteapi.Client
	workspace siteapi.EntityID
}

func ownerOfForms(t *testing.T, env *testhelper.TestEnv, email string, workspaceID int64) formOwner {
	t.Helper()
	return formOwner{site: env.SiteActor(t, email), workspace: testhelper.EID[siteapi.EntityID](workspaceID)}
}

// publish publishes the form on the revision it reads now.
func (o formOwner) publish(t *testing.T, id siteapi.EntityID) error {
	t.Helper()
	form, err := o.site.SiteOnsiteFormsGet(t.Context(), siteapi.SiteOnsiteFormsGetParams{WorkspaceID: o.workspace, OnsiteFormID: id})
	require.NoError(t, err)
	// test writes: the publication is the operation under test: every caller asserts what it opens or its refusal
	_, err = o.site.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: form.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: o.workspace, OnsiteFormID: id})
	return err
}

func (o formOwner) turnRuleOn(t *testing.T) error {
	t.Helper()
	// test writes: the switch is the operation under test: every caller asserts what it changes or its refusal
	_, err := o.site.SiteWorkspacesSetVerifiedAddressRule(t.Context(), &siteapi.SiteSetVerifiedAddressRuleInput{RequireVerifiedAddress: true},
		siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: o.workspace})
	return err
}

func (o formOwner) requiresVerifiedAddress(t *testing.T) bool {
	t.Helper()
	rule, err := o.site.SiteWorkspacesGetVerifiedAddressRule(t.Context(), siteapi.SiteWorkspacesGetVerifiedAddressRuleParams{WorkspaceID: o.workspace})
	require.NoError(t, err)
	return rule.RequireVerifiedAddress
}

func requireConfirmationEmailRefusal(t *testing.T, err error) siteapi.SiteError {
	t.Helper()
	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.SiteErrorCodeConfirmationEmailRequired, refused.Code.Value)
	return refused
}

// comparableHeaders are the headers of an answer, its cookies included, without those that differ
// between any two answers.
func comparableHeaders(response *httptest.ResponseRecorder) http.Header {
	headers := response.Header().Clone()
	headers.Del("Date")
	headers.Del("X-Request-ID")
	return headers
}

// askedForConfirmation are the addresses whose confirmation email is queued.
func askedForConfirmation(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return lo.Map(env.JobRowsOf(t, confirmationrequests.SendArgs{}.Kind()), func(row *rivertype.JobRow, _ int) string {
		var args confirmationrequests.SendArgs
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
		return args.Destination
	})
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
	submit := func(address string) *httptest.ResponseRecorder {
		return submitFormAnswers(t, env, form, version, fixtures.SqConfirmerCollectKey, "filling-of-"+address, map[string]any{"email": address}, false)
	}

	first := submit(newAddress)
	expected := comparableHeaders(first)
	assert.Equal(t, http.StatusOK, first.Code)
	assert.JSONEq(t, `{"outcome":"accepted"}`, first.Body.String())
	for _, address := range append(mailed[1:], silent...) {
		response := submit(address)
		headers := comparableHeaders(response)
		assert.Equal(t, first.Code, response.Code, address)
		assert.Equal(t, first.Body.String(), response.Body.String(), address)
		assert.Equal(t, expected, headers, address)
	}

	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.ElementsMatch(t, mailed, recipients)
}

func TestAFormWithoutTheRuleSendsTheConfirmationEmailOnlyToAnAddressThatLeftEverything(t *testing.T) {
	env := testhelper.Setup(t)
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormFormsReadySignupID)
	version := displayedFormVersion(t, env, fixtures.FormsReadyCollectKey, form)

	for _, address := range []string{"first-visit@example.com", fixtures.ContactFormsReadyKnownEmail, fixtures.ContactFormsReadyLeftEmail} {
		response := submitFormAnswers(t, env, form, version, fixtures.FormsReadyCollectKey, "filling-of-"+address, map[string]any{"email": address}, false)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	}

	asked := askedForConfirmation(t, env)
	assert.Equal(t, []string{fixtures.ContactFormsReadyLeftEmail}, asked)
}

// Every way to a live form is a Publish, and with the rule on and no confirmation email set up none of
// them passes: a draft's first one, an email field added to a live form, and a stopped form started again.
func TestAFormThatAsksForAnEmailIsNotPublishedWithoutTheConfirmationEmail(t *testing.T) {
	for name, formID := range map[string]int64{
		"a draft": fixtures.OnsiteFormFormsUnsetDraftID, "an added field": fixtures.OnsiteFormFormsUnsetMessageID, "a stopped form": fixtures.OnsiteFormFormsUnsetStoppedID,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := ownerOfForms(t, env, fixtures.SqOwnerEmail, fixtures.FormsUnsetID)
			form := testhelper.EID[siteapi.EntityID](formID)
			before := displayedFormVersion(t, env, fixtures.FormsUnsetCollectKey, form)

			_, reviewed := owner.site.SiteOnsiteFormsReview(t.Context(), siteapi.SiteOnsiteFormsReviewParams{WorkspaceID: owner.workspace, OnsiteFormID: form})
			refused := owner.publish(t, form)

			requireConfirmationEmailRefusal(t, reviewed)
			requireConfirmationEmailRefusal(t, refused)
			after := displayedFormVersion(t, env, fixtures.FormsUnsetCollectKey, form)
			assert.Equal(t, before, after, "what the visitor sees stays as it was")
		})
	}
}

func TestAFormIsPublishedWithTheConfirmationEmailSetUpOrWithoutAnEmailField(t *testing.T) {
	for _, tc := range []struct {
		name         string
		workspace    int64
		key          string
		publishedNow int64
	}{
		{"set up", fixtures.SqConfirmerID, fixtures.SqConfirmerCollectKey, fixtures.OnsiteFormSqConfirmerDraftID},
		{"no email field", fixtures.FormsUnsetID, fixtures.FormsUnsetCollectKey, fixtures.OnsiteFormFormsUnsetMessageDraftID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := ownerOfForms(t, env, fixtures.SqOwnerEmail, tc.workspace)
			form := testhelper.EID[siteapi.EntityID](tc.publishedNow)

			err := owner.publish(t, form)

			require.NoError(t, err)
			displayed := displayedFormVersion(t, env, tc.key, form)
			assert.NotEmpty(t, displayed)
		})
	}
}

// The refusal names a live form that holds the rule off, and the rule stays off.
func TestTheVerifiedAddressRuleIsNotTurnedOnOverALiveFormWithoutTheConfirmationEmail(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerOfForms(t, env, fixtures.SqOwnerEmail, fixtures.FormsHeldBackID)

	refused := owner.turnRuleOn(t)

	answer := requireConfirmationEmailRefusal(t, refused)
	on := owner.requiresVerifiedAddress(t)
	assert.Contains(t, answer.Form.Value, fixtures.OnsiteFormFormsHeldBackSignupName)
	assert.False(t, on)
}

// A confirmation email whose Sending domain is gone or no longer verified would be held, so it counts as not
// set up (ADR 0428): the refusals name the domain, and the form and the rule stay as they were.
func TestAFormIsNotPublishedWhileTheDomainOfTheConfirmationEmailIsNotVerified(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerOfForms(t, env, fixtures.SqOwnerEmail, fixtures.FormsDomainLostID)
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormFormsDomainLostDraftID)

	_, reviewed := owner.site.SiteOnsiteFormsReview(t.Context(), siteapi.SiteOnsiteFormsReviewParams{WorkspaceID: owner.workspace, OnsiteFormID: form})
	refused := owner.publish(t, form)

	inReview, answer := requireConfirmationEmailRefusal(t, reviewed), requireConfirmationEmailRefusal(t, refused)
	displayed := displayedFormVersion(t, env, fixtures.FormsDomainLostCollectKey, form)
	assert.Contains(t, inReview.Form.Value, fixtures.SendingDomainFormsDomainLostDomain)
	assert.Contains(t, answer.Form.Value, fixtures.SendingDomainFormsDomainLostDomain)
	assert.Empty(t, displayed)
}

func TestTheVerifiedAddressRuleIsNotTurnedOnWhileTheDomainOfTheConfirmationEmailIsDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerOfForms(t, env, fixtures.SqOwnerEmail, fixtures.FormsDomainDeletedID)

	refused := owner.turnRuleOn(t)

	answer := requireConfirmationEmailRefusal(t, refused)
	on := owner.requiresVerifiedAddress(t)
	assert.Contains(t, answer.Form.Value, fixtures.SendingDomainFormsDomainDeletedDomain)
	assert.Contains(t, answer.Form.Value, fixtures.OnsiteFormFormsDomainDeletedSignupName)
	assert.False(t, on)
}

// Neither a live form without an email field nor a stopped one with it holds the rule off, and no form
// does once the confirmation email is set up.
func TestTheVerifiedAddressRuleIsTurnedOnOverFormsThatNeedNoConfirmationEmail(t *testing.T) {
	for name, workspaceID := range map[string]int64{"no live email field": fixtures.FormsMessageID, "set up": fixtures.FormsReadyID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := ownerOfForms(t, env, fixtures.SqOwnerEmail, workspaceID)

			err := owner.turnRuleOn(t)

			require.NoError(t, err)
			on := owner.requiresVerifiedAddress(t)
			assert.True(t, on)
		})
	}
}

// A form stopped while a visitor fills it still takes the answer for an hour. With the rule on and no
// confirmation email set up, no click can bring the tracking permission the visitor gave, so it counts
// at once, except for an address that left everything.
func TestAFormKeepsThePermissionWhenNoConfirmationEmailCanAskForIt(t *testing.T) {
	env := testhelper.Setup(t)
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormFormsUnsetStoppedID)
	version := strconv.Itoa(fixtures.OnsiteFormVersionFormsUnsetStoppedID)
	const permitted, silent = "permitted@example.com", "not-permitted@example.com"

	for address, permission := range map[string]bool{permitted: true, silent: false, fixtures.ContactFormsUnsetLeftEmail: true} {
		response := submitFormAnswers(t, env, form, version, fixtures.FormsUnsetCollectKey, "filling-of-"+address,
			map[string]any{"email": address, "permission": permission}, false)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		assert.JSONEq(t, `{"outcome":"accepted"}`, response.Body.String(), address)
	}

	grants := testhelper.Queued[*contactevents.EngagementTrackingGranted](t, env, systemevent.EmailEngagementTrackingGranted)
	granted := lo.Map(grants, func(grant *contactevents.EngagementTrackingGranted, _ int) string { return grant.Destination })
	asked := askedForConfirmation(t, env)
	assert.Equal(t, []string{permitted}, granted)
	assert.Empty(t, asked)
}

// displayedSwitch is the switch as the form's configuration carries it, with the version it names.
func displayedSwitch(t *testing.T, env *testhelper.TestEnv, key string, id siteapi.EntityID) (version string, on bool) {
	t.Helper()
	config := getFormHost(t, env, "/forms/config", url.Values{"key": {key}})
	require.Equal(t, http.StatusOK, config.Code, config.Body.String())
	var body formsapi.FormConfig
	require.NoError(t, body.UnmarshalJSON(config.Body.Bytes()))
	form, found := lo.Find(body.Forms, func(form formsapi.PublishedForm) bool { return string(form.ID) == string(id) })
	require.True(t, found, "the form is live")
	return string(form.Version), form.RequireVerifiedAddress
}

// The visitor's page learns the switch from the configuration, so the version published before the
// change follows it too (ADR 0428).
func TestAPublishedFormFollowsTheVerifiedAddressSwitchWithoutAPublish(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerOfForms(t, env, fixtures.SqOwnerEmail, fixtures.FormsReadyID)
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormFormsReadySignupID)
	version, before := displayedSwitch(t, env, fixtures.FormsReadyCollectKey, form)

	err := owner.turnRuleOn(t)

	require.NoError(t, err)
	same, after := displayedSwitch(t, env, fixtures.FormsReadyCollectKey, form)
	assert.False(t, before)
	assert.True(t, after)
	assert.Equal(t, version, same)
}

// A preview shows what a visitor would see, so it carries the switch too.
func TestAPreviewCarriesTheVerifiedAddressSwitch(t *testing.T) {
	env := testhelper.Setup(t)
	for name, tc := range map[string]struct {
		workspace, form int64
		key             string
		on              bool
	}{
		"on":  {fixtures.SqConfirmerID, fixtures.OnsiteFormSqConfirmerDraftID, fixtures.SqConfirmerCollectKey, true},
		"off": {fixtures.FormsReadyID, fixtures.OnsiteFormFormsReadyDraftID, fixtures.FormsReadyCollectKey, false},
	} {
		t.Run(name, func(t *testing.T) {
			owner := ownerOfForms(t, env, fixtures.SqOwnerEmail, tc.workspace)
			// test writes: the preview's reference is what the read under test takes
			link, err := owner.site.SiteOnsiteFormsPreview(t.Context(), &siteapi.RevisionInput{Revision: 1},
				siteapi.SiteOnsiteFormsPreviewParams{WorkspaceID: owner.workspace, OnsiteFormID: testhelper.EID[siteapi.EntityID](tc.form)})
			require.NoError(t, err)
			body, err := json.Marshal(map[string]string{"key": tc.key, "token": link.Token})
			require.NoError(t, err)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, applink.At(paths.Forms, "preview").On(origin.Origin(env.AppURL)), bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			response := env.Serve(req)

			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
			var preview formsapi.FormPreviewContent
			require.NoError(t, preview.UnmarshalJSON(response.Body.Bytes()))
			assert.Equal(t, tc.on, preview.RequireVerifiedAddress)
		})
	}
}

// The review says what follows a submit: whether the confirmation email goes out and whether the success
// step has the block that says so. A form that asks for no email has neither.
func TestTheReviewOfAFormSaysWhatFollowsASubmit(t *testing.T) {
	env := testhelper.Setup(t)
	for name, tc := range map[string]struct {
		workspace, form int64
		expected        siteapi.NilSiteOnsiteFormAfterSubmit
	}{
		"on without the block": {
			fixtures.SqConfirmerID, fixtures.OnsiteFormSqConfirmerDraftID,
			siteapi.NewNilSiteOnsiteFormAfterSubmit(siteapi.SiteOnsiteFormAfterSubmit{ConfirmationEmail: true}),
		},
		"off with the block": {
			fixtures.FormsReadyID, fixtures.OnsiteFormFormsReadyDraftID,
			siteapi.NewNilSiteOnsiteFormAfterSubmit(siteapi.SiteOnsiteFormAfterSubmit{CheckInbox: true}),
		},
		"no email field": {
			fixtures.FormsUnsetID, fixtures.OnsiteFormFormsUnsetMessageDraftID,
			siteapi.NilSiteOnsiteFormAfterSubmit{Null: true},
		},
	} {
		t.Run(name, func(t *testing.T) {
			owner := ownerOfForms(t, env, fixtures.SqOwnerEmail, tc.workspace)

			review, err := owner.site.SiteOnsiteFormsReview(t.Context(), siteapi.SiteOnsiteFormsReviewParams{
				WorkspaceID: owner.workspace, OnsiteFormID: testhelper.EID[siteapi.EntityID](tc.form),
			})

			require.NoError(t, err)
			assert.Equal(t, tc.expected, review.AfterSubmit)
		})
	}
}
