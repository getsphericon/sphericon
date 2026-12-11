package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The same edit through /api is audited under the token, unlike ingest.
func TestExternalTagCreateIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalAnchor(t)

	_, err := c.TagsApply(t.Context(), &externalapi.ApplyTagInput{Name: "api-tag"},
		externalapi.TagsApplyParams{ContactId: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(got, func(e *events.AuditEntry, _ int) string { return e.Action })
	require.Equal(t, []string{"tag.create"}, actions)
	e := got[0]
	assert.Equal(t, "tag.create", e.Action)
	assert.Equal(t, events.Actor{
		Kind: events.ActorAPIToken, ID: testhelper.ID(fixtures.AnchorTokenID), Name: fixtures.AnchorTokenName,
		Credential: events.Credential{Kind: events.CredentialAPIToken, TokenID: testhelper.ID(fixtures.AnchorTokenID), TokenName: fixtures.AnchorTokenName},
	}, e.Actor)
	assert.Equal(t, "api-tag", e.TargetName)

	// The owner reads it on /site, attributed to the token.
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	list, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAuditList(t.Context(), siteapi.SiteAuditListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	page := list
	require.NotEmpty(t, page.Items)
	listed := page.Items[0]
	assert.Equal(t, siteapi.AuditActionTagCreate, listed.Action)
	assert.Equal(t, siteapi.AuditActorKindAPIToken, listed.Actor.Kind)
	assert.Equal(t, testhelper.ID(fixtures.AnchorTokenID), listed.Actor.ID.Value)
	credential := listed.Credential.Value
	assert.Equal(t, siteapi.AuditCredentialKindAPIToken, credential.Kind, "the Workspace's API token is its own credential")
	assert.Equal(t, testhelper.ID(fixtures.AnchorTokenID), credential.TokenId.Value)
	assert.Equal(t, fixtures.AnchorTokenName, credential.TokenName.Value)
}
