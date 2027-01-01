package apitokens_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestMintStoresAHashedTokenAndReturnsTheValueOnce(t *testing.T) {
	env := testhelper.Setup(t)
	tokens := testhelper.Module[*apitokens.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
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
	s := scoped.New(env.DB, fixtures.AcmeID)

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
	s := scoped.New(env.DB, fixtures.AcmeID)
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
	s := scoped.New(env.DB, fixtures.AcmeID)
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
	s := scoped.New(env.DB, fixtures.AcmeID)

	minted, err := tokens.Mint(ctx, s, apitokens.Input{Name: "short-lived", Scopes: []string{"contacts:read"}})
	require.NoError(t, err)
	id := minted.Token.ID

	require.ErrorIs(t, tokens.Revoke(ctx, scoped.New(env.DB, fixtures.GlobexID), id), apitokens.ErrNotFound,
		"another Workspace cannot revoke it")

	require.NoError(t, tokens.Revoke(ctx, s, id))
	got, err := s.APIToken().Get(ctx, id)
	require.NoError(t, err)
	assert.NotNil(t, got.RevokedAt, "revoked, not removed")

	require.ErrorIs(t, tokens.Revoke(ctx, s, id), apitokens.ErrNotFound, "already revoked")
	assert.ErrorIs(t, tokens.Revoke(ctx, s, 999999), apitokens.ErrNotFound)
}
