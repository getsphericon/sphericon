package contacts

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
)

// shownValueLength is how many characters of a value left out LiveNote quotes. The attempt's
// payload shows it whole.
const shownValueLength = 100

// expectedValues word what a value had to be, for each reason a trait is dropped for.
var expectedValues = map[csvimport.Reason]i18n.ID{
	csvimport.ReasonTooLong:     i18n.WarningsLiveExpectedText,
	csvimport.ReasonNotTimeZone: i18n.WarningsLiveExpectedTimeZone,
	csvimport.ReasonNotCountry:  i18n.WarningsLiveExpectedCountry,
	csvimport.ReasonNotLocale:   i18n.WarningsLiveExpectedLocale,
	csvimport.ReasonNotImageURL: i18n.WarningsLiveExpectedImageUrl,
	birthdayReason:              i18n.WarningsLiveExpectedDate,
}

// LiveNote is what Live Events says, in the Instance's language, of an Identify that was stored
// with warnings: the phone's and each trait left out, "" when there is none. phoneLeftOut says the
// Identify sent a phone the Contact was written without.
func (r Result) LiveNote(phoneLeftOut bool) string {
	var warnings []string
	if lo.Contains(r.Warnings, WarningPhoneConsentNotCarried) {
		warnings = append(warnings, i18n.T(i18n.WarningsLivePhoneConsent, nil))
	}
	if phoneLeftOut {
		warnings = append(warnings, i18n.T(i18n.WarningsLivePhoneLeftOut, nil))
	}
	for _, trait := range r.DroppedTraits {
		limit := textAttributes[trait.Name].limit
		expected := i18n.T(expectedValues[trait.Reason], map[string]any{"Max": limit})
		warnings = append(warnings, i18n.T(i18n.WarningsLiveTraitLeftOut, map[string]any{
			"Trait": trait.Name, "Value": shownValue(trait.Value), "Expected": expected,
		}))
	}
	if len(warnings) == 0 {
		return ""
	}
	return i18n.T(i18n.WarningsLiveStored, map[string]any{"Warnings": strings.Join(warnings, "; ")})
}

// shownValue is a trait's value as JSON writes it, so that a text reads apart from a number, cut to
// shownValueLength.
func shownValue(value any) string {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	// A value decoded from JSON always encodes.
	if err := encoder.Encode(value); err != nil {
		return ""
	}
	shown := []rune(strings.TrimSuffix(out.String(), "\n"))
	if len(shown) <= shownValueLength {
		return string(shown)
	}
	return string(shown[:shownValueLength]) + "…"
}
