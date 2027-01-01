package emailaddress_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/idna"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// An ASCII address is read in its Email case whatever its padding and case.
func TestParseReadsAnASCIIAddressWhateverItsPaddingAndCase(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		address := rapid.StringMatching(`[a-z0-9]{1,12}@[a-z0-9]{1,12}\.[a-z]{2,6}`).Draw(rt, "address")
		cased := rapid.SampledFrom([]string{address, strings.ToUpper(address)}).Draw(rt, "case")
		pad := rapid.StringMatching(`[ \t]{0,3}`).Draw(rt, "pad")

		got, err := emailaddress.Parse(pad + cased + pad)

		require.NoError(rt, err)
		require.Equal(rt, address, got.String())
	})
}

// A Unicode domain becomes its idna.Lookup ASCII form, and the result is its own Email case.
func TestParseConvertsAUnicodeDomainToItsLookupForm(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		local := rapid.StringMatching(`[a-z0-9]{1,12}`).Draw(rt, "local")
		label := rapid.StringMatching(`[a-zäöüéα-ρσ-ω0-9]{1,10}`).Draw(rt, "label")
		domain := label + "." + rapid.SampledFrom([]string{"ελ", "com", "de"}).Draw(rt, "tld")
		ascii, convErr := idna.Lookup.ToASCII(domain)
		require.NoError(rt, convErr, "the generated domains convert")

		got, err := emailaddress.Parse(local + "@" + domain)

		require.NoError(rt, err)
		require.Equal(rt, local+"@"+ascii, got.String())
		require.Equal(rt, ascii, got.Domain())
		require.Equal(rt, local, got.Local())
		again, err := emailaddress.Parse(got.String())
		require.NoError(rt, err)
		require.Equal(rt, got, again)
	})
}

// firstAndSecondRead is what Parse gives raw, and what it gives its own result: "" for a refusal.
func firstAndSecondRead(raw string) (first, second string) {
	got, err := emailaddress.Parse(raw)
	if err != nil {
		return "", ""
	}
	again, err := emailaddress.Parse(got.String())
	if err != nil {
		return got.String(), ""
	}
	return got.String(), again.String()
}

// Whatever comes in, Parse reads an address that is its own Email case, or refuses it as required
// or invalid.
func TestParseReadsOrRefusesWhateverComesIn(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		raw := rapid.String().Draw(rt, "raw")

		first, second := firstAndSecondRead(raw)
		_, err := emailaddress.Parse(raw)

		require.Equal(rt, first, second)
		require.Contains(rt, []error{nil, emailaddress.ErrRequired, emailaddress.ErrInvalid}, err, "%q", raw)
	})
}

func TestParseRefusals(t *testing.T) {
	_, err := emailaddress.Parse("  \t")
	require.ErrorIs(t, err, emailaddress.ErrRequired)
	for _, raw := range []string{"no-at", "a@b@c.com", "Anna <a@b.com>", "a@" + strings.Repeat("a", 330) + ".com", "a@xn--.com", "a@exa mple.com"} {
		_, err := emailaddress.Parse(raw)
		assert.ErrorIs(t, err, emailaddress.ErrInvalid, raw)
	}
}

func TestParseExample(t *testing.T) {
	got, err := emailaddress.Parse(" Info@BÜCHER.de ")
	require.NoError(t, err)
	assert.Equal(t, "info@xn--bcher-kva.de", got.String())
	assert.Equal(t, "xn--bcher-kva.de", got.Domain())
}

// An address read from JSON is in its Email case, and one that was written reads back as itself.
func TestAnAddressInJSONIsParsedAndRoundTrips(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		local := rapid.StringMatching(`[a-z0-9]{1,12}`).Draw(rt, "local")
		label := rapid.StringMatching(`[a-zäöüé0-9]{1,10}`).Draw(rt, "label")
		typed := " " + strings.ToUpper(local) + "@" + label + ".de "
		want, err := emailaddress.Parse(typed)
		require.NoError(rt, err)

		var read struct {
			From emailaddress.Address `json:"from"`
		}
		sent, err := json.Marshal(map[string]string{"from": typed})
		require.NoError(rt, err)
		require.NoError(rt, json.Unmarshal(sent, &read))
		require.Equal(rt, want, read.From)

		written, err := json.Marshal(read)
		require.NoError(rt, err)
		var again struct {
			From emailaddress.Address `json:"from"`
		}
		require.NoError(rt, json.Unmarshal(written, &again))
		require.Equal(rt, want, again.From)
	})
}

func TestAnAddressInJSONThatIsNoAddressIsRefusedAndABlankOneIsNone(t *testing.T) {
	var read struct {
		From emailaddress.Address `json:"from"`
	}

	err := json.Unmarshal([]byte(`{"from":"not an address"}`), &read)
	require.ErrorIs(t, err, emailaddress.ErrInvalid)

	require.NoError(t, json.Unmarshal([]byte(`{"from":"  "}`), &read))
	assert.Equal(t, emailaddress.Address(""), read.From)
}
