package server_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The other pairs of site and external handlers state a domain error once too: both surfaces
// render the message of the owning module. A case with a `head` compares the start of the message,
// because the module appends what is wrong with this input.

// headOf is the first n bytes of text, all of it when n is zero or past its end.
func headOf(text string, n int) string {
	if n <= 0 || n >= len(text) {
		return text
	}
	return text[:n]
}

func TestPairRefusalsReadTheSameOnBothSurfaces(t *testing.T) {
	const missing = 99999
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	scopes := []apitokens.Scope{
		apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite,
		apitokens.ScopeSegmentsRead, apitokens.ScopeWebhooksRead,
		apitokens.ScopeWebhooksWrite, apitokens.ScopeWebhooksTest,
		apitokens.ScopeIntegrationsRead, apitokens.ScopeContactsRead,
		apitokens.ScopeContactsWrite,
	}

	cases := []pairCase{
		{
			name: "rule not found", want: "rule not found",
			site: func(c *siteapi.Client) error {
				return refusalOf(c.SiteRulesGet(t.Context(), siteapi.SiteRulesGetParams{WorkspaceID: ws, RuleID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				return refusalOf(c.RulesGet(t.Context(), externalapi.RulesGetParams{RuleID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
		{
			name: "a tag action without a tag", want: "tag is required",
			site: func(c *siteapi.Client) error {
				// test writes: the site create of a rule with a blank tag action is refused with "tag is required"
				return refusalOf(c.SiteRulesCreate(t.Context(), &siteapi.SiteCreateRuleInput{Name: siteapi.NewOptName("x"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "signup"),
					Actions: []siteapi.SiteRuleActionInput{{Type: siteapi.RuleActionTypeApplyTag, Tag: siteapi.NewOptString("  ")}}}, siteapi.SiteRulesCreateParams{WorkspaceID: ws}))
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API create of a rule with a blank tag action is refused with "tag is required"
				return refusalOf(c.RulesCreate(t.Context(), &externalapi.CreateRuleInput{Name: "x", TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "signup"),
					Actions: []externalapi.RuleActionInput{applyTagAction("  ")}}, externalapi.RulesCreateParams{}))
			},
		},
		{
			name: "segment not found", want: "segment not found",
			site: func(c *siteapi.Client) error {
				return refusalOf(c.SiteSegmentsGet(t.Context(), siteapi.SiteSegmentsGetParams{WorkspaceID: ws, SegmentID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				return refusalOf(c.SegmentsGet(t.Context(), externalapi.SegmentsGetParams{SegmentID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
		{
			name: "automation not found", want: "automation not found",
			site: func(c *siteapi.Client) error {
				return refusalOf(c.SiteAutomationsGet(t.Context(), siteapi.SiteAutomationsGetParams{WorkspaceID: ws, AutomationID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				return refusalOf(c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
		{
			name: "invalid trigger", want: "invalid trigger: ", head: len("invalid trigger: "),
			site: func(c *siteapi.Client) error {
				// test writes: the site create of an automation on message.sent is refused with "invalid trigger: "
				return refusalOf(c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{Name: "x", Trigger: testhelper.SiteTrigger(systemevent.MessageSent)},
					siteapi.SiteAutomationsCreateParams{WorkspaceID: ws}))
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API create of an automation on message.sent is refused with "invalid trigger: "
				return refusalOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{Name: "x", Trigger: testhelper.ExternalTrigger(systemevent.MessageSent)}, externalapi.AutomationsCreateParams{}))
			},
		},
		{
			name: "a blank tag name", want: "name must not be empty",
			site: func(c *siteapi.Client) error {
				// test writes: the site tag with a blank name on Alice is refused with "name must not be empty"
				return refusalOf(c.SiteTagsApply(t.Context(), &siteapi.ApplyTagInput{Name: " "},
					siteapi.SiteTagsApplyParams{WorkspaceID: ws, ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactAliceID)}))
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API tag with a blank name on Alice is refused with "name must not be empty"
				return refusalOf(c.TagsApply(t.Context(), &externalapi.ApplyTagInput{Name: " "}, externalapi.TagsApplyParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactAliceID)}))
			},
		},
		{
			name: "tag contact not found", want: "contact not found",
			site: func(c *siteapi.Client) error {
				// test writes: the site tag on an unknown contact is refused with "contact not found"
				return refusalOf(c.SiteTagsApply(t.Context(), &siteapi.ApplyTagInput{Name: "vip"},
					siteapi.SiteTagsApplyParams{WorkspaceID: ws, ContactID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API tag on an unknown contact is refused with "contact not found"
				return refusalOf(c.TagsApply(t.Context(), &externalapi.ApplyTagInput{Name: "vip"}, externalapi.TagsApplyParams{ContactID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
		{
			name: "tag not found", want: "tag not found",
			site: func(c *siteapi.Client) error {
				// test writes: the site delete of an unknown tag is refused with "tag not found"
				return c.SiteTagsDelete(t.Context(), siteapi.SiteTagsDeleteParams{WorkspaceID: ws, TagID: testhelper.EID[siteapi.EntityID](missing)})
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API delete of an unknown tag is refused with "tag not found"
				return c.TagsDelete(t.Context(), externalapi.TagsDeleteParams{TagID: testhelper.EID[externalapi.EntityID](missing)})
			},
		},
		{
			name: "webhook not found", want: "webhook not found",
			site: func(c *siteapi.Client) error {
				return refusalOf(c.SiteWebhooksGet(t.Context(), siteapi.SiteWebhooksGetParams{WorkspaceID: ws, WebhookID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				return refusalOf(c.WebhooksGet(t.Context(), externalapi.WebhooksGetParams{WebhookID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
		{
			name: "webhook url", want: "url must be an absolute http or https URL",
			site: func(c *siteapi.Client) error {
				// test writes: the site create of a webhook with "not a url" is refused with "url must be an absolute http or https URL"
				return refusalOf(c.SiteWebhooksCreate(t.Context(), &siteapi.CreateWebhookInput{URL: "not a url", EventTypes: []siteapi.WebhookEventSelectionInput{testhelper.SiteSystemWebhook(systemevent.ContactCreated)}},
					siteapi.SiteWebhooksCreateParams{WorkspaceID: ws}))
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API create of a webhook with "not a url" is refused with "url must be an absolute http or https URL"
				return refusalOf(c.WebhooksCreate(t.Context(), &externalapi.CreateWebhookInput{URL: "not a url", EventTypes: []externalapi.WebhookEventSelectionInput{testhelper.ExternalSystemWebhook(systemevent.ContactCreated)}}, externalapi.WebhooksCreateParams{}))
			},
		},
		{
			name: "webhook event type", want: "Choose a valid event and applicable Channels",
			site: func(c *siteapi.Client) error {
				// test writes: the site test of a webhook with a blank event type is refused with "Choose a valid event and applicable Channels"
				return refusalOf(c.SiteWebhooksTest(t.Context(), &siteapi.TestWebhookInput{EventType: testhelper.SiteCustomerWebhook(" ")},
					siteapi.SiteWebhooksTestParams{WorkspaceID: ws, WebhookID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API test of a webhook with a blank event type is refused with "Choose a valid event and applicable Channels"
				return refusalOf(c.WebhooksTest(t.Context(), &externalapi.TestWebhookInput{EventType: testhelper.ExternalCustomerWebhook(" ")}, externalapi.WebhooksTestParams{WebhookID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
		{
			name: "integration not found", want: "integration not found",
			site: func(c *siteapi.Client) error {
				return refusalOf(c.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceID: ws, IntegrationID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				return refusalOf(c.IntegrationsGet(t.Context(), externalapi.IntegrationsGetParams{IntegrationID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
	}
	runPairs(t, scopes, cases)
}

// refusalOf is the error of a call's two results: the refusal a case asks for.
func refusalOf[T any](_ T, err error) error {
	return err
}

// problemDetail is the detail of the problem a refused call of either surface carries; anything
// else fails the test.
func problemDetail(t *testing.T, err error) string {
	t.Helper()
	if site, ok := errors.AsType[*siteapi.SiteErrorStatusCodeWithHeaders](err); ok {
		return testhelper.SiteMessage(site.Response)
	}
	ext, ok := errors.AsType[*externalapi.ProblemDetailsStatusCodeWithHeaders](err)
	require.Truef(t, ok, "not a refusal: %v", err)
	return ext.Response.Detail.Value
}

// problemErrors is a refusal's reasons by the path of the field each is about, as both surfaces
// answer them.
func problemErrors(t *testing.T, err error) map[string][]string {
	t.Helper()
	if site, ok := errors.AsType[*siteapi.SiteErrorStatusCodeWithHeaders](err); ok {
		fields := make(map[string][]string, len(site.Response.Fields))
		for field, message := range site.Response.Fields {
			fields[testhelper.FieldPointer(field)] = []string{message}
		}
		return fields
	}
	ext, ok := errors.AsType[*externalapi.ProblemDetailsStatusCodeWithHeaders](err)
	require.Truef(t, ok, "not a refusal: %v", err)
	return testhelper.FieldDetails(ext.Response.Errors)
}

// pairCase is one refusal asked of the site and the external handler of the same operation.
type pairCase struct {
	name string
	want string
	// head is how much of the message is compared: all of it when zero.
	head int
	site func(c *siteapi.Client) error
	ext  func(c *externalapi.Client) error
}

// runPairs asks each case of an Acme owner on /site and of an Acme token holding scopes on /api,
// and compares both messages with the one the case wants.
func runPairs(t *testing.T, scopes []apitokens.Scope, cases []pairCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			siteText := problemDetail(t, tc.site(env.SiteActor(t, fixtures.OwnerJohnEmail)))
			extText := problemDetail(t, tc.ext(env.ExternalScoped(t, scopes...)))

			assert.Equal(t, tc.want, headOf(siteText, tc.head), "site")
			assert.Equal(t, tc.want, headOf(extText, tc.head), "external")
		})
	}
}

// The refusals of the Contact, Privacy request, Captured message, token, Enrollment and Sending
// domain modules read the same on both surfaces too: each module returns its sentinel and the
// error handler renders it.
func TestContactAndSendingRefusalsReadTheSameOnBothSurfaces(t *testing.T) {
	const missing = 99999
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	scopes := []apitokens.Scope{
		apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite,
		apitokens.ScopeContactsErase, apitokens.ScopeContactsExport,
		apitokens.ScopeCapturedMessagesRead, apitokens.ScopeTokensWrite,
		apitokens.ScopeSendingDomainsRead, apitokens.ScopeSendingDomainsWrite,
		apitokens.ScopeEnrollmentsRead, apitokens.ScopeAutomationsRead,
		apitokens.ScopeAuditRead,
	}

	cases := []pairCase{
		{
			name: "contact not found", want: "contact not found",
			site: func(c *siteapi.Client) error {
				return refusalOf(c.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{WorkspaceID: ws, ContactID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				return refusalOf(c.ContactsGet(t.Context(), externalapi.ContactsGetParams{ContactID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
		{
			name: "contact alias key taken", want: "email already exists",
			site: func(c *siteapi.Client) error {
				// test writes: the site create of a contact with Alice's email is refused with "email already exists"
				return refusalOf(c.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString(fixtures.ContactAliceEmail)},
					siteapi.SiteContactsCreateParams{WorkspaceID: ws}))
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API create of a contact with Alice's email is refused with "email already exists"
				return refusalOf(c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail)}, externalapi.ContactsCreateParams{}))
			},
		},
		{
			name: "erased contact not found", want: "contact not found",
			site: func(c *siteapi.Client) error {
				// test writes: the site delete of an unknown contact is refused with "contact not found"
				return c.SiteContactsDelete(t.Context(), siteapi.SiteContactsDeleteParams{WorkspaceID: ws, ContactID: testhelper.EID[siteapi.EntityID](missing)})
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API delete of an unknown contact is refused with "contact not found"
				return c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: testhelper.EID[externalapi.EntityID](missing)})
			},
		},
		{
			name: "nothing to erase for an address", want: "nothing found for this email address or visitor id",
			site: func(c *siteapi.Client) error {
				// test writes: the site erase of an unknown address is refused with "nothing found for this email address or visitor id"
				return c.SitePrivacyErasuresCreate(t.Context(), &siteapi.SitePrivacyRequestInput{Email: "nobody.at.all@example.com"}, siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: ws})
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API erase of an unknown address is refused with "nothing found for this email address or visitor id"
				return c.PrivacyErasuresCreate(t.Context(), &externalapi.PrivacyRequestInput{Email: "nobody.at.all@example.com"}, externalapi.PrivacyErasuresCreateParams{})
			},
		},
		{
			name: "export contact not found", want: "contact not found",
			site: func(c *siteapi.Client) error {
				// test writes: the site export of an unknown contact is refused with "contact not found"
				return refusalOf(c.SiteContactDataExportsCreate(t.Context(), siteapi.SiteContactDataExportsCreateParams{WorkspaceID: ws, ContactID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API export of an unknown contact is refused with "contact not found"
				return refusalOf(c.ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{ContactID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
		{
			name: "captured message not found", want: "captured message not found",
			site: func(c *siteapi.Client) error {
				return refusalOf(c.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{WorkspaceID: ws, CapturedMessageID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				return refusalOf(c.CapturedMessagesGet(t.Context(), externalapi.CapturedMessagesGetParams{CapturedMessageID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
		{
			name: "token not found", want: "token not found",
			site: func(c *siteapi.Client) error {
				// test writes: the site delete of an unknown token is refused with "token not found"
				return c.SiteTokensDelete(t.Context(), siteapi.SiteTokensDeleteParams{WorkspaceID: ws, TokenID: testhelper.EID[siteapi.EntityID](missing)})
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API delete of an unknown token is refused with "token not found"
				return c.AuthTokensDelete(t.Context(), externalapi.AuthTokensDeleteParams{TokenID: testhelper.EID[externalapi.EntityID](missing)})
			},
		},
		{
			name: "enrollments of no automation", want: "automation not found",
			site: func(c *siteapi.Client) error {
				return refusalOf(c.SiteEnrollmentsList(t.Context(), siteapi.SiteEnrollmentsListParams{WorkspaceID: ws, AutomationID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				return refusalOf(c.EnrollmentsList(t.Context(), externalapi.EnrollmentsListParams{AutomationID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
		{
			name: "enrollment not found", want: "enrollment not found",
			site: func(c *siteapi.Client) error {
				return refusalOf(c.SiteEnrollmentsGet(t.Context(), siteapi.SiteEnrollmentsGetParams{WorkspaceID: ws, EnrollmentID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				return refusalOf(c.EnrollmentsGet(t.Context(), externalapi.EnrollmentsGetParams{EnrollmentID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
		{
			name: "sending domain not found", want: "sending domain not found",
			site: func(c *siteapi.Client) error {
				return refusalOf(c.SiteSendingDomainsGet(t.Context(), siteapi.SiteSendingDomainsGetParams{WorkspaceID: ws, SendingDomainID: testhelper.EID[siteapi.EntityID](missing)}))
			},
			ext: func(c *externalapi.Client) error {
				return refusalOf(c.SendingDomainsGet(t.Context(), externalapi.SendingDomainsGetParams{SendingDomainID: testhelper.EID[externalapi.EntityID](missing)}))
			},
		},
		{
			name: "sending domain already added", want: "this domain is already added",
			site: func(c *siteapi.Client) error {
				// test writes: the site add of the Codebasics domain again is refused with "this domain is already added"
				return refusalOf(c.SiteSendingDomainsCreate(t.Context(), &siteapi.CreateSendingDomainInput{Domain: fixtures.SendingDomainCodebasicsDomain},
					siteapi.SiteSendingDomainsCreateParams{WorkspaceID: ws}))
			},
			ext: func(c *externalapi.Client) error {
				// test writes: the API add of the Codebasics domain again is refused with "this domain is already added"
				return refusalOf(c.SendingDomainsCreate(t.Context(), &externalapi.CreateSendingDomainInput{Domain: fixtures.SendingDomainCodebasicsDomain}, externalapi.SendingDomainsCreateParams{}))
			},
		},
		{
			name: "audit cursor never handed out", want: "the cursor is not one the audit log returned",
			site: func(c *siteapi.Client) error {
				return refusalOf(c.SiteAuditList(t.Context(), siteapi.SiteAuditListParams{WorkspaceID: ws, Cursor: siteapi.NewOptString("nope")}))
			},
			ext: func(c *externalapi.Client) error {
				return refusalOf(c.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{Cursor: externalapi.NewOptString("nope")}))
			},
		},
	}
	runPairs(t, scopes, cases)
}
