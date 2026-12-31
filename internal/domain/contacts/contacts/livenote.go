package contacts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// shownValueLength is how many characters of a value left out LiveNote quotes. The attempt's
// payload shows it whole.
const shownValueLength = 100

// LiveNote is what Live Events says, in the Instance's language, of an Identify that was stored
// with warnings: the phone's and each trait left out, "" when there is none.
func (r Result) LiveNote() string {
	var warnings []string
	if r.leftOut.email {
		warnings = append(warnings, i18n.T(i18n.WarningsLiveEmailTaken, nil))
	}
	if r.leftOut.phone {
		warnings = append(warnings, i18n.T(i18n.WarningsLivePhoneTaken, nil))
	}
	if lo.Contains(r.Warnings, WarningPhoneConsentNotCarried) {
		warnings = append(warnings, i18n.T(i18n.WarningsLivePhoneConsent, nil))
	}
	if r.PhoneLeftOut {
		warnings = append(warnings, i18n.T(i18n.WarningsLivePhoneLeftOut, nil))
	}
	for _, trait := range r.DroppedTraits {
		expected := expectedValue(trait)
		warnings = append(warnings, i18n.T(i18n.WarningsLiveTraitLeftOut, map[string]any{
			"Trait": trait.Name, "Value": shownValue(trait.Value), "Expected": expected,
		}))
	}
	if len(warnings) == 0 {
		return ""
	}
	return i18n.T(i18n.WarningsLiveStored, map[string]any{"Warnings": strings.Join(warnings, "; ")})
}

// expectedValue words what trait had to be, or what it needed.
func expectedValue(trait DroppedTrait) string {
	// The two traits that are no text.
	switch trait.Name {
	case fieldname.Birthday:
		return i18n.T(i18n.WarningsLiveExpectedDate, nil)
	case fieldname.EmailVerified:
		// A boolean is left out only for want of the address it speaks of.
		if _, boolean := trait.Value.(bool); boolean {
			return i18n.T(i18n.WarningsLiveExpectedEmailTrait, nil)
		}
		return i18n.T(i18n.WarningsLiveExpectedBoolean, nil)
	}
	a := textAttributes[trait.Name]
	return i18n.T(a.expected, map[string]any{"Max": a.limit})
}

// shownValue is a trait's value as JSON writes it, so that a text reads apart from a number, cut to
// shownValueLength.
func shownValue(value any) string {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	// A value decoded from JSON always encodes; any other is still shown.
	if err := encoder.Encode(value); err != nil {
		slog.Warn("could not encode a trait left out", "error", err)
		out.Reset()
		fmt.Fprint(&out, value)
	}
	shown := []rune(strings.TrimSuffix(out.String(), "\n"))
	if len(shown) <= shownValueLength {
		return string(shown)
	}
	return string(shown[:shownValueLength]) + "…"
}
