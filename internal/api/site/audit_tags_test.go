package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Applying a new Tag on /ui creates it, and the entry names the signed-in User.
func TestSiteTagCreateIsAuditedUnderTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteTagsApply(t.Context(), &siteapi.ApplyTagInput{Name: "audited-tag"},
		siteapi.SiteTagsApplyParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactBobID)})
	require.NoError(t, err)

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	gotActions := auditActions(got)
	require.Equal(t, []auditaction.Action{"tag.create"}, gotActions)
	e := got[0]
	assert.Equal(t, events.Actor{Kind: events.ActorUser, ID: testhelper.ID(fixtures.OwnerJohnID), Name: "John", Credential: events.Credential{Kind: events.CredentialSession}}, e.Actor)
	assert.Equal(t, "audited-tag", e.TargetName)
	assert.Equal(t, map[string]any{"name": map[string]any{"to": "audited-tag"}}, e.Diff)

	// Applying it again is idempotent and records nothing more.
	_, err = c.SiteTagsApply(t.Context(), &siteapi.ApplyTagInput{Name: "audited-tag"},
		siteapi.SiteTagsApplyParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactBobID)})
	require.NoError(t, err)
	again := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Equal(t, got, again)
}
