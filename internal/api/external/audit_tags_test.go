package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// The same edit through /api is audited under the token, unlike ingest.
func TestExternalTagCreateIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalAnchor(t)

	_, err := c.TagsApply(t.Context(), &externalapi.ApplyTagInput{Name: "api-tag"},
		externalapi.TagsApplyParams{ContactID: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(got, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{"tag.create"}, actions)
	e := got[0]
	assert.Equal(t, auditaction.Action("tag.create"), e.Action)
	assert.Equal(t, events.Actor{
		Kind: events.ActorAPIToken, ID: testhelper.ID(fixtures.AnchorTokenID), Name: fixtures.AnchorTokenName,
		Credential: events.Credential{Kind: events.CredentialAPIToken, TokenID: testhelper.ID(fixtures.AnchorTokenID), TokenName: fixtures.AnchorTokenName},
	}, e.Actor)
	assert.Equal(t, "api-tag", e.TargetName)
}
