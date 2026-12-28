package signup_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

func ownerInput(email, name string) signup.CreateOwnerInput {
	return signup.CreateOwnerInput{Email: email, Name: name}
}

func TestCreateOwnerNamesTheOrganizationAndTheWorkspaceByTheSameRule(t *testing.T) {
	for name, c := range map[string]struct {
		input                   signup.CreateOwnerInput
		organization, workspace string
	}{
		"a company address": {ownerInput("ada@northwind.com", "Ada"), "Northwind", "northwind.com"},
		"a free mailbox":    {ownerInput("ada@gmail.com", "Ada"), "Ada", "Ada workspace"},
		"a name of their choice": {
			signup.CreateOwnerInput{Email: "ada@northwind.com", Name: "Ada", Organization: "Engines"}, "Engines", "northwind.com",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))

			// test writes: CreateOwner is the operation under test
			owner, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), c.input)

			require.NoError(t, err)
			assert.Equal(t, []string{c.organization, c.workspace}, []string{owner.Organization, owner.Workspace})
			made := placeOf(t, env, c.input.Email)
			assert.Equal(t, []string{c.organization, c.workspace}, made)
		})
	}
}

// placeOf is the Organization and the Workspace the User at email owns one of each of.
func placeOf(t *testing.T, env *testhelper.TestEnv, email string) []string {
	t.Helper()
	owned, err := env.Unscoped.Membership.Query().
		Where(membership.HasUserWith(user.Email(emailaddress.Address(email)))).
		QueryWorkspace().WithOrganization().Only(t.Context())
	require.NoError(t, err)
	return []string{owned.Edges.Organization.Name, owned.Name}
}

func TestOnSelfHostedCreateOwnerJoinsTheOrganizationAndTakesNoNameForIt(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithFirstRun())
	owners := testhelper.Module[*signup.OwnerCreation](env)
	// test writes: the first Owner of the Instance, made by the operation under test
	_, err := owners.CreateOwner(t.Context(), ownerInput("ada@northwind.com", "Ada"))
	require.NoError(t, err)

	// test writes: the refused CreateOwner is the operation under test
	_, refused := owners.CreateOwner(t.Context(), signup.CreateOwnerInput{Email: "bob@initech.com", Name: "Bob", Organization: "Initech"})
	// test writes: CreateOwner is the operation under test
	bob, err := owners.CreateOwner(t.Context(), ownerInput("bob@initech.com", "Bob"))

	require.ErrorIs(t, refused, signup.ErrOrganizationExists)
	require.NoError(t, err)
	assert.Equal(t, []string{"Northwind", "initech.com"}, []string{bob.Organization, bob.Workspace})
}

func TestCreateOwnerRefusesAMalformedEmail(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)

	// test writes: the refused CreateOwner is the operation under test
	_, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), ownerInput("not-an-email", "Ada"))

	require.ErrorIs(t, err, validation.ErrEmailInvalid)
	taken, err := acc.EmailTaken(t.Context(), "not-an-email")
	require.NoError(t, err)
	assert.False(t, taken, "a refusal creates no User")
}

func TestCreateOwnerMakesTheUserAndReturnsItsOneTimePassword(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)

	// test writes: CreateOwner is the operation under test: it makes the User and returns its one-time password
	owner, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), ownerInput("ada@example.com", "Ada Lovelace"))

	require.NoError(t, err)
	assert.NotEmpty(t, owner.Password)
	taken, err := acc.EmailTaken(t.Context(), "ada@example.com")
	require.NoError(t, err)
	assert.True(t, taken)
}

func TestCreateOwnerOfATakenEmailIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the refused CreateOwner is the operation under test
	owner, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), ownerInput(fixtures.OwnerJohnEmail, "John"))

	require.ErrorIs(t, err, users.ErrEmailTaken)
	assert.Empty(t, owner)
}

func TestCreateOwnerRefusesANameEmptyToTheEye(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)

	// test writes: the refused CreateOwner is the operation under test
	owner, err := testhelper.Module[*signup.OwnerCreation](env).CreateOwner(t.Context(), ownerInput("ada@example.com", "   "))

	require.ErrorIs(t, err, validation.ErrUserNameRequired)
	assert.Empty(t, owner)
	taken, err := acc.EmailTaken(t.Context(), "ada@example.com")
	require.NoError(t, err)
	assert.False(t, taken, "a refusal creates no User")
}
