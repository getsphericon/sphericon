package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Applying a new Tag on /site creates it, and the entry names the signed-in User.
func TestSiteTagCreateIsAuditedUnderTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteTagsApply(t.Context(), &siteapi.ApplyTagInput{Name: "audited-tag"},
		siteapi.SiteTagsApplyParams{WorkspaceId: fixtures.AcmePublicID, ContactId: idStr(fixtures.ContactBobID)})
	require.NoError(t, err)

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	require.Len(t, got, 1)
	e := got[0]
	assert.Equal(t, "tag.create", e.Action)
	assert.Equal(t, events.Actor{Kind: events.ActorUser, ID: testhelper.ID(fixtures.OwnerJohnID), Name: "John", Credential: events.Credential{Kind: events.CredentialSession}}, e.Actor)
	assert.Equal(t, "audited-tag", e.TargetName)
	assert.Equal(t, map[string]any{"name": map[string]any{"to": "audited-tag"}}, e.Diff)

	// Applying it again is idempotent and records nothing more.
	_, err = c.SiteTagsApply(t.Context(), &siteapi.ApplyTagInput{Name: "audited-tag"},
		siteapi.SiteTagsApplyParams{WorkspaceId: fixtures.AcmePublicID, ContactId: idStr(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Len(t, env.QueuedEvents(t, events.NameAuditEntry), 1)
}
