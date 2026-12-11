package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/providers"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	todo = siteapi.SiteSetupStepStatusTodo
	done = siteapi.SiteSetupStepStatusDone
)

func setupChecklist(t *testing.T, email string, workspaceID siteapi.EntityId) *siteapi.SiteSetupProgress {
	t.Helper()
	c := testhelper.Setup(t).SiteActor(t, email)
	out, err := c.SiteSetupChecklistGet(t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	return out
}

func TestSiteSetupChecklistRequiresAuth(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteAnonymous(t).SiteSetupChecklistGet(t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.Error(t, err)
}

func TestSiteSetupChecklistHidesAForeignWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteSetupChecklistGet(t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteSetupChecklistStates(t *testing.T) {
	tests := []struct {
		name        string
		owner       string
		workspaceID siteapi.EntityId
		want        siteapi.SiteSetupSteps
		complete    bool
	}{
		{"empty Workspace", fixtures.OwnerSallyEmail, testhelper.EID[siteapi.EntityId](fixtures.HooliID),
			siteapi.SiteSetupSteps{Integration: todo, Contact: todo}, false},
		{"Email with a domain awaiting verification", fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID),
			siteapi.SiteSetupSteps{Integration: done, Contact: done}, true},
		{"Contacts without an Integration", fixtures.InitechOwnerOlgaEmail, testhelper.EID[siteapi.EntityId](fixtures.InitechID),
			siteapi.SiteSetupSteps{Integration: todo, Contact: done}, false},
		{"SMS with Contacts", fixtures.KrustyOwnerKentEmail, testhelper.EID[siteapi.EntityId](fixtures.KrustyID),
			siteapi.SiteSetupSteps{Integration: done, Contact: done}, true},
		{"a fully set up Workspace", fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
			siteapi.SiteSetupSteps{Integration: done, Contact: done}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := setupChecklist(t, tc.owner, tc.workspaceID)
			assert.Equal(t, tc.want, got.Steps)
			assert.Equal(t, tc.complete, !got.CompletedAt.Null, "complete is having a moment")
		})
	}
}

func TestSiteSetupChecklistCompletesBeforeTheFirstSendAndStaysComplete(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, "maya@brightpath.example")
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.SandboxID)
	read := func() *siteapi.SiteSetupProgress {
		t.Helper()
		out, err := c.SiteSetupChecklistGet(t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceId: workspaceID})
		require.NoError(t, err)
		return out
	}

	_, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: smtpInput("smtp.example.com", "test-password"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	before := read()
	assert.Equal(t, siteapi.SiteSetupSteps{Integration: done, Contact: todo}, before.Steps)
	assert.True(t, before.CompletedAt.Null)

	contact, err := c.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{
		Email: siteapi.NewOptString("first@example.com"),
	}, siteapi.SiteContactsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)

	first := read()
	require.False(t, first.CompletedAt.Null)
	assert.Equal(t, siteapi.SiteSetupSteps{Integration: done, Contact: done}, first.Steps)

	err = c.SiteContactsDelete(t.Context(), siteapi.SiteContactsDeleteParams{WorkspaceId: workspaceID, ID: contact.ID})
	require.NoError(t, err)
	after := read()
	assert.Equal(t, todo, after.Steps.Contact)
	assert.Equal(t, first.CompletedAt, after.CompletedAt)
}

func TestSiteSetupChecklistCountsATelegramBot(t *testing.T) {
	got := setupChecklist(t, fixtures.SabreOwnerSueEmail, testhelper.EID[siteapi.EntityId](fixtures.SabreID))

	assert.Equal(t, done, got.Steps.Integration)
}

func TestSiteSetupChecklistIgnoresTestInboxesAndArchivedIntegrations(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.DB.Scoped(fixtures.GlobexID).Integration().Update().
		Where(integration.ProviderNEQ(providers.Inbox)).
		SetIsDefault(false).SetDiscardedAt(time.Now()).Save(t.Context())
	require.NoError(t, err)

	c := env.SiteActor(t, fixtures.OwnerJaneEmail)
	got, err := c.SiteSetupChecklistGet(t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	require.NoError(t, err)

	assert.Equal(t, siteapi.SiteSetupSteps{Integration: todo, Contact: done}, got.Steps)
	assert.True(t, got.CompletedAt.Null)
}
