package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// verifiedFrom is an address on Acme's verified Sending domain (SendingDomainVerified).
const verifiedFrom = "hello@mail.acme.com"

func setUpConfirmationEmail(t *testing.T, c *siteapi.Client, in siteapi.SiteUpdateConfirmationEmailInput) (*siteapi.SiteConfirmationEmail, error) {
	t.Helper()
	return setUpConfirmationEmailIn(t, c, fixtures.AcmeID, in)
}

func setUpConfirmationEmailIn(t *testing.T, c *siteapi.Client, workspaceID int64, in siteapi.SiteUpdateConfirmationEmailInput) (*siteapi.SiteConfirmationEmail, error) {
	t.Helper()
	// test writes: the confirmation email setup is the operation under test: every caller asserts what it saves or refuses, the Unicode sender included
	return c.SiteWorkspacesSetConfirmationEmail(t.Context(), &in,
		siteapi.SiteWorkspacesSetConfirmationEmailParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
}

func TestTheConfirmationEmailReadsAsTheDefaultsNamingTheWorkspaceUntilSetUp(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := env.SiteActor(t, fixtures.SqOwnerEmail).SiteWorkspacesGetConfirmationEmail(t.Context(),
		siteapi.SiteWorkspacesGetConfirmationEmailParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.FormsHeldBackID)})
	require.NoError(t, err)

	assert.Empty(t, got.FromEmail, "not set up")
	assert.Empty(t, got.FromName)
	assert.Equal(t, fixtures.FormsHeldBackName, got.Defaults.FromName)
	assert.Contains(t, got.Defaults.Subject, fixtures.FormsHeldBackName)
	assert.Contains(t, got.Defaults.Intro, fixtures.FormsHeldBackName)
	assert.Empty(t, got.ButtonLabel)
	assert.Empty(t, got.Closing)
	assert.Equal(t, "Confirm my address", got.Defaults.ButtonLabel)
	assert.Contains(t, got.Defaults.Closing, fixtures.FormsHeldBackName)
}

func TestAnAdminSetsUpTheConfirmationEmailAndABlankTextGoesBackToItsDefault(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)

	saved, err := setUpConfirmationEmail(t, admin, siteapi.SiteUpdateConfirmationEmailInput{
		FromEmail: verifiedFrom, FromName: siteapi.NewOptString("  Acme news "),
		Subject: siteapi.NewOptString("Please confirm"), Intro: siteapi.NewOptString(" "),
	})
	require.NoError(t, err)

	assert.Equal(t, verifiedFrom, saved.FromEmail)
	assert.Equal(t, "Acme news", saved.FromName)
	assert.Equal(t, "Please confirm", saved.Subject)
	assert.Empty(t, saved.Intro, "a blank intro is the default")
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	entryActions := auditActions(entries)
	assert.Equal(t, []auditaction.Action{auditaction.WorkspaceUpdate}, entryActions)
}

func TestTheButtonLabelAndClosingLineAreSavedWithoutTheSpacesAroundThem(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	form := siteapi.SiteUpdateConfirmationEmailInput{
		FromEmail: verifiedFrom, ButtonLabel: siteapi.NewOptString("  Yes, sign me up ☃ "), Closing: siteapi.NewOptString("Not you, Zoé? "),
	}

	set, err := setUpConfirmationEmail(t, admin, form)

	require.NoError(t, err)
	assert.Equal(t, "Yes, sign me up ☃", set.ButtonLabel)
	assert.Equal(t, "Not you, Zoé?", set.Closing)
	acme := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.Equal(t, new("Yes, sign me up ☃"), acme.ConfirmationButtonLabel)
	assert.Equal(t, new("Not you, Zoé?"), acme.ConfirmationClosing)
}

// Greenlight has both texts of its own. A blank label and an absent closing line bring the defaults back.
func TestClearingTheButtonLabelAndClosingLineBringsTheirDefaultsBack(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	form := siteapi.SiteUpdateConfirmationEmailInput{FromEmail: "hello@mail.greenlight.test", ButtonLabel: siteapi.NewOptString(" ")}

	cleared, err := setUpConfirmationEmailIn(t, owner, fixtures.GreenlightID, form)

	require.NoError(t, err)
	assert.Empty(t, cleared.ButtonLabel)
	assert.Empty(t, cleared.Closing)
	greenlight := env.Unscoped.Workspace.GetX(t.Context(), fixtures.GreenlightID)
	assert.Nil(t, greenlight.ConfirmationButtonLabel)
	assert.Nil(t, greenlight.ConfirmationClosing)
}

func TestAConfirmationFromOutsideAVerifiedSendingDomainIsRefusedOnSave(t *testing.T) {
	for name, from := range map[string]siteapi.EmailAddress{
		"a domain still unverified":   "hello@news.acme.com",
		"a domain that was not added": "hello@elsewhere.example",
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

			_, err := setUpConfirmationEmail(t, owner, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: from})

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, map[string]string(refused.Fields), "fromEmail")
			acme := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
			assert.Equal(t, verifiedFrom, acme.ConfirmationFromEmail.String())
		})
	}
}

func TestAMemberDoesNotReadTheConfirmationEmail(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := member.SiteWorkspacesGetConfirmationEmail(t.Context(), siteapi.SiteWorkspacesGetConfirmationEmailParams{WorkspaceID: eid(fixtures.AcmeID)})

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestAMemberDoesNotSetUpTheConfirmationEmail(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	form := siteapi.SiteUpdateConfirmationEmailInput{FromEmail: verifiedFrom, Subject: siteapi.NewOptString("Please confirm")}

	_, err := setUpConfirmationEmail(t, member, form)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	acme := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.Nil(t, acme.ConfirmationSubject)
}
