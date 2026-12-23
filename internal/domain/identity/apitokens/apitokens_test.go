package apitokens_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/internal/domain/identity/admission"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestMintStoresAHashedTokenAndReturnsTheValueOnce(t *testing.T) {
	env := testhelper.Setup(t)
	tokens := testhelper.Module[*apitokens.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	expires := time.Now().Add(time.Hour)

	got, err := tokens.Mint(ctx, s, apitokens.Input{
		Name: "  CI  ", Scopes: []string{"contacts:read", "contacts:read", "events:write"}, ExpiresAt: &expires,
	})
	require.NoError(t, err)

	assert.Equal(t, "CI", got.Token.Name, "name is trimmed")
	assert.Equal(t, []string{"contacts:read", "events:write"}, got.Token.Scopes, "scopes are de-duplicated")
	assert.NotNil(t, got.Token.ExpiresAt)
	assert.Equal(t, int64(fixtures.AcmeID), got.Token.WorkspaceID)

	parsed := credentials.APIToken.Parse(got.Value)
	require.NotNil(t, parsed, "the value is a well-formed token")
	assert.Equal(t, got.Token.Prefix, parsed.Prefix)
	assert.True(t, credentials.VerifySecret(parsed.Secret, got.Token.SecretHash))
	assert.NotContains(t, got.Token.SecretHash, parsed.Secret)
}

func TestMintRefusesABlankNameAndUnknownScopes(t *testing.T) {
	env := testhelper.Setup(t)
	tokens := testhelper.Module[*apitokens.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	_, err := tokens.Mint(ctx, s, apitokens.Input{Name: "  ", Scopes: []string{"contacts:read"}})
	require.ErrorIs(t, err, validation.ErrNameBlank)

	_, err = tokens.Mint(ctx, s, apitokens.Input{Name: "x", Scopes: []string{"contacts:read", "root:all"}})
	require.ErrorIs(t, err, apitokens.ErrUnknownScope)
	unknown, ok := errors.AsType[*validation.RefusalError](err)
	require.True(t, ok, "got %v", err)
	assert.Equal(t, "scopes", unknown.Field())
}

func TestMintWithinNeverGrantsAScopeTheMinterLacks(t *testing.T) {
	env := testhelper.Setup(t)
	tokens := testhelper.Module[*apitokens.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	minter := apitokens.Minter{Scopes: []string{"tokens:write", "contacts:read"}}

	ok, err := tokens.MintWithin(ctx, s, minter, apitokens.Input{Name: "child", Scopes: []string{"contacts:read"}})
	require.NoError(t, err)
	assert.Equal(t, []string{"contacts:read"}, ok.Token.Scopes)

	_, err = tokens.MintWithin(ctx, s, minter, apitokens.Input{Name: "child", Scopes: []string{"contacts:read", "emails:send"}})
	require.ErrorIs(t, err, apitokens.ErrScopeEscalation)

	_, err = tokens.MintWithin(ctx, s, minter, apitokens.Input{Name: "denied", Scopes: []string{"mcp:send"}})
	require.ErrorIs(t, err, apitokens.ErrScopeEscalation)
	denied, err := s.APIToken().Query().Where(apitoken.Name("denied")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, denied, "a refused mint creates nothing")
}

// A token that expires mints none that outlives it: the new one names an expiry, no later than its own.
func TestMintWithinNeverOutlivesTheMinter(t *testing.T) {
	env := testhelper.Setup(t)
	tokens := testhelper.Module[*apitokens.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	ends := time.Now().Add(24 * time.Hour)
	minter := apitokens.Minter{Scopes: []string{"tokens:write"}, ExpiresAt: &ends}
	mint := func(expires *time.Time) error {
		_, err := tokens.MintWithin(t.Context(), s, minter, apitokens.Input{Name: "child", Scopes: []string{"tokens:write"}, ExpiresAt: expires})
		return err
	}

	never := mint(nil)
	later := mint(new(ends.Add(time.Second)))
	same := mint(&ends)

	require.ErrorIs(t, never, apitokens.ErrExpiryEscalation)
	require.ErrorIs(t, later, apitokens.ErrExpiryEscalation)
	require.NoError(t, same)
}

func TestRevokeRetiresOnceAndIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	tokens := testhelper.Module[*apitokens.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	minted, err := tokens.Mint(ctx, s, apitokens.Input{Name: "short-lived", Scopes: []string{"contacts:read"}})
	require.NoError(t, err)
	id := minted.Token.ID

	require.ErrorIs(t, tokens.Revoke(ctx, env.DB.Scoped(fixtures.GlobexID), id), apitokens.ErrNotFound,
		"another Workspace cannot revoke it")

	require.NoError(t, tokens.Revoke(ctx, s, id))
	got, err := s.APIToken().Get(ctx, id)
	require.NoError(t, err)
	assert.NotNil(t, got.RevokedAt, "revoked, not removed")

	require.ErrorIs(t, tokens.Revoke(ctx, s, id), apitokens.ErrNotFound, "already revoked")
	assert.ErrorIs(t, tokens.Revoke(ctx, s, 999999), apitokens.ErrNotFound)
}

// bootstrapModule is the module of an Instance whose bootstrap token is configured ("" for none).
func bootstrapModule(env *testhelper.TestEnv, configured string) *apitokens.Module {
	return apitokens.New(env.Unscoped, testhelper.Module[*workspaces.Module](env), testhelper.Module[*oauthclients.Module](env), testhelper.Module[*admission.Module](env), configured, time.Now)
}

// The bootstrap mints the first token, with no caller token to name a Workspace: into the oldest
// one, for the request that presents the configured bootstrap token.
func TestBootstrapMintsTheFirstTokenIntoTheOldestWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	m := bootstrapModule(env, "boot-secret")
	in := apitokens.Input{Name: "first", Scopes: []string{"tokens:write"}}

	_, err := m.Bootstrap(t.Context(), "another", in)
	require.ErrorIs(t, err, apitokens.ErrBootstrapTokenInvalid)

	minted, err := m.Bootstrap(t.Context(), "boot-secret", in)
	require.NoError(t, err)
	row := env.Unscoped.APIToken.GetX(t.Context(), minted.Token.ID)
	assert.EqualValues(t, fixtures.AcmeID, row.WorkspaceID, "the oldest Workspace")
	assert.Equal(t, []string{"tokens:write"}, row.Scopes)
	assert.NotEmpty(t, minted.Value)
}

func TestBootstrapAdmitsNoneWithoutAConfiguredToken(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := bootstrapModule(env, "").Bootstrap(t.Context(), "", apitokens.Input{Name: "first"})

	require.ErrorIs(t, err, apitokens.ErrBootstrapTokenInvalid, "an empty token never matches an unset one")
}
