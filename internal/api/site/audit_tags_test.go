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
func TestSiteTagsApplyOfANewTagIsAuditedUnderTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagsApplyParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}
	form := &siteapi.ApplyTagInput{Name: "audited-tag"}

	_, err := john.SiteTagsApply(t.Context(), form, params)

	require.NoError(t, err)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := auditActions(entries)
	require.Equal(t, []auditaction.Action{auditaction.TagCreate}, actions)
	assert.Equal(t, events.Actor{
		Kind: events.ActorUser, ID: testhelper.ID(fixtures.OwnerJohnID), Name: fixtures.OwnerJohnName,
		Credential: events.Credential{Kind: events.CredentialSession},
	}, entries[0].Actor)
	assert.Equal(t, "audited-tag", entries[0].TargetName)
	assert.Equal(t, map[string]any{"name": map[string]any{"to": "audited-tag"}}, entries[0].Diff)
}

// Applying a Tag the Contact has is idempotent and records nothing.
func TestSiteTagsApplyOfATagTheContactHasIsNotAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagsApplyParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactAliceID)}
	form := &siteapi.ApplyTagInput{Name: fixtures.TagVipName}

	_, err := john.SiteTagsApply(t.Context(), form, params)

	require.NoError(t, err)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Empty(t, entries)
}
