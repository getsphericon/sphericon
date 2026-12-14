package users_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// The lookup of a login address ignores its case, so an address typed in another case than the
// stored one still finds its User.
func TestUserByEmailIgnoresTheCaseOfTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)

	typed, err := emailaddress.Parse("Info@GetSphericon.com")
	require.NoError(t, err)
	found, err := acc.UserByEmail(t.Context(), typed)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.OwnerJohnID, found.ID)

	_, err = acc.UserByEmail(t.Context(), "nobody@example.com")
	assert.True(t, ent.IsNotFound(err))
}
