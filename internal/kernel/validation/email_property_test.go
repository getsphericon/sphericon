package validation_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// A plain address is read in its Email case whatever padding and case it comes in.
func TestEmailReadsAPlainAddressWhateverItsPaddingAndCase(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		address := rapid.StringMatching(`[a-z0-9]{1,12}@[a-z0-9]{1,12}\.[a-z]{2,6}`).Draw(rt, "address")
		cased := rapid.SampledFrom([]string{address, strings.ToUpper(address)}).Draw(rt, "case")
		pad := rapid.StringMatching(`[ \t]{0,3}`).Draw(rt, "pad")
		raw := pad + cased + pad

		got, err := validation.Email(fieldname.Email, raw)

		require.NoErrorf(rt, err, "%q", raw)
		require.Equalf(rt, address, got, "%q", raw)
	})
}

// Whatever comes in, Email either reads an address, which it reads again as itself, or refuses it
// as required or invalid.
func TestEmailReadsOrRefusesWhateverComesIn(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		raw := rapid.String().Draw(rt, "raw")

		got, err := validation.Email(fieldname.Email, raw)

		refused := errors.Is(err, validation.ErrEmailRequired) || errors.Is(err, validation.ErrEmailInvalid)
		require.Truef(rt, err == nil || refused, "%q: unexpected error %v", raw, err)
		again, err := validation.Email(fieldname.Email, got)
		require.Truef(rt, refused || (err == nil && again == got), "%q: read as %q, then as %q (%v)", raw, got, again, err)
	})
}
