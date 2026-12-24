package apitokens_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// withBootstrapToken configures the Instance's bootstrap token.
func withBootstrapToken() testhelper.Option {
	return testhelper.WithConfig(func(c *config.Config) { c.BootstrapToken = "boot-secret" })
}

// The bootstrap mints the first token, with no caller token to name a Workspace: into the oldest
// one, for the request that presents the configured bootstrap token.
func TestBootstrapMintsTheFirstTokenIntoTheOldestWorkspace(t *testing.T) {
	env := testhelper.Setup(t, withBootstrapToken())

	minted, err := testhelper.Module[*apitokens.Bootstrap](env).Mint(t.Context(), "boot-secret", apitokens.Input{Name: "first", Scopes: []string{"tokens:write"}})

	require.NoError(t, err)
	row := env.Unscoped.APIToken.GetX(t.Context(), minted.Token.ID)
	assert.EqualValues(t, fixtures.AcmeID, row.WorkspaceID, "the oldest Workspace")
	assert.Equal(t, []string{"tokens:write"}, row.Scopes)
	assert.NotEmpty(t, minted.Value)
}

// The bootstrap token mints once: the spend outlives the revocation of the token it minted, and only
// the right token learns of it.
func TestASpentBootstrapMintsNoMore(t *testing.T) {
	env := testhelper.Setup(t, withBootstrapToken())
	b := testhelper.Module[*apitokens.Bootstrap](env)
	minted, err := b.Mint(t.Context(), "boot-secret", apitokens.Input{Name: "first"})
	require.NoError(t, err)
	// test writes: the revocation is what the spend must outlive
	require.NoError(t, testhelper.Module[*apitokens.Module](env).Revoke(t.Context(), env.DB.Scoped(fixtures.AcmeID), minted.Token.ID))

	_, again := b.Mint(t.Context(), "boot-secret", apitokens.Input{Name: "second"})
	_, wrong := b.Mint(t.Context(), "another", apitokens.Input{Name: "second"})

	require.ErrorIs(t, again, apitokens.ErrBootstrapTokenSpent)
	require.ErrorIs(t, wrong, apitokens.ErrBootstrapTokenInvalid)
	second, err := env.Unscoped.APIToken.Query().Where(apitoken.Name("second")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, second, "a refused bootstrap creates nothing")
}

func TestARefusedInputDoesNotSpendTheBootstrap(t *testing.T) {
	env := testhelper.Setup(t, withBootstrapToken())
	b := testhelper.Module[*apitokens.Bootstrap](env)

	_, refused := b.Mint(t.Context(), "boot-secret", apitokens.Input{Name: "first", Scopes: []string{"everything"}})
	_, err := b.Mint(t.Context(), "boot-secret", apitokens.Input{Name: "first", Scopes: []string{"tokens:write"}})

	require.ErrorIs(t, refused, apitokens.ErrUnknownScope)
	require.NoError(t, err)
}

func TestTwoFirstBootstrapsAtOnceMintOneToken(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed(), withBootstrapToken())
	b := testhelper.Module[*apitokens.Bootstrap](env)
	var wg sync.WaitGroup
	errs := make([]error, 2)
	names := []string{"left", "right"}

	for i := range errs {
		wg.Go(func() { _, errs[i] = b.Mint(t.Context(), "boot-secret", apitokens.Input{Name: names[i]}) })
	}
	wg.Wait()

	assert.ElementsMatch(t, []bool{true, false}, []bool{errs[0] == nil, errs[1] == nil})
	require.ErrorIs(t, errors.Join(errs...), apitokens.ErrBootstrapTokenSpent)
	_, err := env.Unscoped.APIToken.Query().Where(apitoken.NameIn(names...)).Only(t.Context())
	require.NoError(t, err, "one of the two names one token")
}

func TestBootstrapAdmitsNoneWithoutAConfiguredToken(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := testhelper.Module[*apitokens.Bootstrap](env).Mint(t.Context(), "", apitokens.Input{Name: "first"})

	require.ErrorIs(t, err, apitokens.ErrBootstrapTokenInvalid, "an empty token never matches an unset one")
}
