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

func acmeRevision(t *testing.T, env *testhelper.TestEnv) siteapi.Revision {
	t.Helper()
	return siteapi.Revision(env.WorkspaceRevision(t.Context(), t, fixtures.AcmeID))
}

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

func TestClearingTheButtonLabelAndClosingLineBringsTheirDefaultsBack(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)

	set, err := setUpConfirmationEmail(t, admin, siteapi.SiteUpdateConfirmationEmailInput{
		FromEmail: verifiedFrom, ButtonLabel: siteapi.NewOptString("  Yes, sign me up ☃ "), Closing: siteapi.NewOptString("Not you, Zoé? "),
	})
	require.NoError(t, err)
	cleared, err := setUpConfirmationEmail(t, admin, siteapi.SiteUpdateConfirmationEmailInput{
		FromEmail: verifiedFrom, ButtonLabel: siteapi.NewOptString(" "),
	})
	require.NoError(t, err)

	assert.Equal(t, "Yes, sign me up ☃", set.ButtonLabel)
	assert.Equal(t, "Not you, Zoé?", set.Closing)
	assert.Empty(t, cleared.ButtonLabel)
	assert.Empty(t, cleared.Closing)
}

func TestAConfirmationFromOutsideAVerifiedSendingDomainIsRefusedOnSave(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for _, from := range []string{"hello@news.acme.com", "hello@elsewhere.example"} {
		_, err := setUpConfirmationEmail(t, owner, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: siteapi.EmailAddress(from)})

		refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, map[string]string(refused.Fields), "fromEmail", from)
	}
	got, err := owner.SiteWorkspacesGetConfirmationEmail(t.Context(),
		siteapi.SiteWorkspacesGetConfirmationEmailParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.Equal(t, verifiedFrom, got.FromEmail, "as it was")
}

func TestAMemberNeitherReadsNorSetsUpTheConfirmationEmail(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, read := member.SiteWorkspacesGetConfirmationEmail(t.Context(),
		siteapi.SiteWorkspacesGetConfirmationEmailParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	_, saved := setUpConfirmationEmail(t, member, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: verifiedFrom})

	testhelper.SiteRefusal(t, read, http.StatusForbidden)
	testhelper.SiteRefusal(t, saved, http.StatusForbidden)
}
