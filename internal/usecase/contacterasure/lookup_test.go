package contacterasure_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// A Privacy request address is read as a stored address is (validation.Email, whose tests hold the
// rule): a padded address in another case finds what the address itself finds.
func TestLookupReadsAPaddedAddressInAnotherCaseAsTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	erasure := testhelper.Module[*contacterasure.UseCase](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	want, err := erasure.Lookup(t.Context(), acme, fixtures.ContactAliceEmail)
	require.NoError(t, err)

	got, err := erasure.Lookup(t.Context(), acme, " \t"+strings.ToUpper(fixtures.ContactAliceEmail)+" ")

	require.NoError(t, err)
	assert.True(t, got.ContactHeld)
	assert.Equal(t, want, got)
}

// Whatever is neither a plain address nor a phone number, a blank value, a named address or a number
// without its country code, a lookup refuses as ErrInvalidAddress.
func TestLookupRefusesWhatIsNeitherAnAddressNorANumber(t *testing.T) {
	env := testhelper.Setup(t)
	erasure := testhelper.Module[*contacterasure.UseCase](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)

	_, blankErr := erasure.Lookup(t.Context(), acme, "  ")
	_, namedErr := erasure.Lookup(t.Context(), acme, "Alice <"+fixtures.ContactAliceEmail+">")
	_, localErr := erasure.Lookup(t.Context(), acme, "(415) 555-0100")

	require.ErrorIs(t, blankErr, contacterasure.ErrInvalidAddress)
	require.ErrorIs(t, namedErr, contacterasure.ErrInvalidAddress)
	require.ErrorIs(t, localErr, contacterasure.ErrInvalidAddress)
}
