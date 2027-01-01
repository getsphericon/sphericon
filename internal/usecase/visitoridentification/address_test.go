package visitoridentification_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/visitoridentification"
)

func addressToken(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	claims["exp"] = time.Now().Add(time.Minute).Unix()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(fixtures.IdentitySecretStarkSecret))
	require.NoError(t, err)
	return token
}

// ADR 0265: an Identity token that signs sub and the new email replaces the email of the Contact
// its sub finds; the same Identify without a token only fills.
func TestAProvenIdentifyReplacesTheEmailOfTheContactItsSubjectFindsAndAClaimDoesNot(t *testing.T) {
	for name, tc := range map[string]struct {
		token string
		want  string
	}{
		"token":    {addressToken(t, jwt.MapClaims{"sub": "address-1", "email": "moved.address1@example.com"}), "moved.address1@example.com"},
		"no token": {"", "old.address1@example.com"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			id := int64(fixtures.ContactAddress1ID)
			in := visitoridentification.Input{
				VisitorID: "dev-address-1", SubjectID: new("address-1"), Email: new("moved.address1@example.com"), IdentityToken: tc.token,
			}

			require.NoError(t, testhelper.Module[*visitoridentification.UseCase](env).Identify(t.Context(), scoped.New(env.DB, fixtures.StarkID), in))

			got, err := env.Unscoped.Contact.Get(t.Context(), id)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got.Email.String())
		})
	}
}

// A new address another Contact holds is left out; the Identify is still stored, its Visitor bound.
func TestAProvenIdentifyWhoseNewAddressAnotherContactHoldsIsStoredWithoutIt(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.ContactAddress2ID)

	err := testhelper.Module[*visitoridentification.UseCase](env).Identify(t.Context(), scoped.New(env.DB, fixtures.StarkID), visitoridentification.Input{
		VisitorID: "dev-address-2", Traits: map[string]any{"firstName": "Kept"},
		IdentityToken: addressToken(t, jwt.MapClaims{"sub": "address-2", "email": "taken.address2@example.com"}),
	})
	require.NoError(t, err)

	got, err := env.Unscoped.Contact.Get(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, "old.address2@example.com", got.Email.String())
	assert.Equal(t, "Kept", lo.FromPtr(got.FirstName))
	v, err := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.StarkID), visitor.VisitorID("dev-address-2")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, id, lo.FromPtr(v.ContactID))
}
