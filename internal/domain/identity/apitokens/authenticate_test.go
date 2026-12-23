package apitokens_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Workspace's API token acts as itself; a Personal token as its User, with the token as the
// credential (ADR 0061).
func TestAuthenticateNamesWhoTheTokenActsAs(t *testing.T) {
	env := testhelper.Setup(t)
	tokens := testhelper.Module[*apitokens.Module](env)
	ctx := t.Context()

	got, err := tokens.Authenticate(ctx, credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.AnchorTokenSecret))
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.AnchorTokenID, got.Token.ID)
	assert.EqualValues(t, fixtures.AcmeID, got.Token.WorkspaceID)
	assert.Equal(t, events.ActorAPIToken, got.Actor.Kind)
	assert.Nil(t, got.Token.Edges.Membership, "the Workspace's token is no User's")

	got, err = tokens.Authenticate(ctx, credentials.APIToken.Value(fixtures.AcmeMaryPersonalTokenPrefix, fixtures.AcmeMaryPersonalTokenSecret))
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.AcmeMaryPersonalTokenID, got.Token.ID)
	assert.Equal(t, events.ActorUser, got.Actor.Kind)
	assert.Equal(t, events.CredentialPersonalToken, got.Actor.Credential.Kind)
	require.NotNil(t, got.Token.Edges.Membership)
	assert.NotNil(t, got.Token.Edges.Membership.Edges.Workspace, "loaded for the Role the scopes are bounded by")
}

func TestAuthenticateRefusesEveryUnusableToken(t *testing.T) {
	env := testhelper.Setup(t)
	tokens := testhelper.Module[*apitokens.Module](env)
	valid := credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.AnchorTokenSecret)

	for name, token := range map[string]string{
		"empty":          "",
		"malformed":      "not-a-token",
		"unknown prefix": credentials.APIToken.Value("nosuchprefix", fixtures.AnchorTokenSecret),
		"wrong secret":   credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.ContractTokenSecret),
		"short secret":   credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.AnchorTokenSecret[1:]),
		"revoked":        credentials.APIToken.Value(fixtures.RevokedTokenPrefix, fixtures.RevokedTokenSecret),
		"expired":        credentials.APIToken.Value(fixtures.ExpiredTokenPrefix, fixtures.ExpiredTokenSecret),
		// Lou is Deactivated in Initech: the token itself was never revoked.
		"of a Deactivated member": credentials.APIToken.Value(fixtures.InitechLapsedLouPersonalTokenPrefix, fixtures.InitechLapsedLouPersonalTokenSecret),
		"valid prefix cut":        valid[:len(valid)-len(fixtures.AnchorTokenSecret)-1],
	} {
		_, err := tokens.Authenticate(t.Context(), token)
		assert.ErrorIs(t, err, apitokens.ErrInvalidToken, name)
	}
}
