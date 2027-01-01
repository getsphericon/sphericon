package contacterasure_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

var apiRequester = contacterasure.Requester{Kind: contactevents.RequestedByAPIToken, ID: 1}

func TestAnErasureNamesExactlyOneIdentifier(t *testing.T) {
	env := testhelper.Setup(t)
	erasure := testhelper.Module[*contacterasure.UseCase](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)

	neither := erasure.Erase(t.Context(), acme, contacterasure.Identifier{}, apiRequester)
	both := erasure.Erase(t.Context(), acme, contacterasure.Identifier{Address: new(fixtures.ContactAliceEmail), VisitorID: new("vis-1")}, apiRequester)
	idAndEmail := erasure.Erase(t.Context(), acme, contacterasure.Identifier{ContactID: fixtures.ContactAliceID, Address: new(fixtures.ContactAliceEmail)}, apiRequester)
	emptyVisitor := erasure.Erase(t.Context(), acme, contacterasure.Identifier{VisitorID: new("")}, apiRequester)

	userAndID := erasure.Erase(t.Context(), acme, contacterasure.Identifier{ContactID: fixtures.ContactAliceID, UserID: fixtures.OwnerJohnID}, apiRequester)

	require.ErrorIs(t, userAndID, contacterasure.ErrIdentifier, "a User's id is an identifier of its own")
	require.ErrorIs(t, neither, contacterasure.ErrIdentifier)
	require.ErrorIs(t, both, contacterasure.ErrIdentifier)
	require.ErrorIs(t, idAndEmail, contacterasure.ErrIdentifier)
	require.ErrorIs(t, emptyVisitor, contacterasure.ErrIdentifier, "an empty visitor id names nothing")
}

func TestAnErasureByAnAddressThatIsNotOnePlainAddressIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	err := testhelper.Module[*contacterasure.UseCase](env).Erase(t.Context(), scoped.New(env.DB, fixtures.AcmeID),
		contacterasure.Identifier{Address: new("Alice <" + fixtures.ContactAliceEmail + ">")}, apiRequester)

	require.ErrorIs(t, err, contacterasure.ErrInvalidAddress)
	_, err = env.Unscoped.Contact.Get(t.Context(), fixtures.ContactAliceID)
	require.NoError(t, err, "nothing is erased")
}
