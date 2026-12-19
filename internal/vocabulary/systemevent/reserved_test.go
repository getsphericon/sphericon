package systemevent_test

import (
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// An action in one of the system's namespaces is reserved however it is cased or padded; one
// outside them never is.
func TestReservedActionIgnoresCaseAndPadding(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		prefix := rapid.SampledFrom([]string{
			"email.", "marketing.", "contact.", "automation.", "telegram.", "sms.",
			"message.", "onsite_form.", "audit.", "needs_attention.", "suppression.", "instance_activity.",
		}).Draw(t, "prefix")
		rest := rapid.StringMatching(`[a-z_]{1,12}`).Draw(t, "rest")
		pad := rapid.StringMatching(`[ \t]{0,3}`).Draw(t, "pad")
		cased := rapid.SampledFrom([]func(string) string{strings.ToLower, strings.ToUpper}).Draw(t, "case")

		assert.True(t, systemevent.ReservedAction(pad+cased(prefix+rest)+pad))
	})
}

func TestCustomerActionsAreNotReserved(t *testing.T) {
	outsideSystemNamespaces := func(action string) bool {
		return lo.NoneBy([]string{
			"email.", "marketing.", "contact.", "automation.", "telegram.", "sms.",
			"message.", "onsite_form.", "audit.", "needs_attention.", "suppression.", "instance_activity.",
		}, func(prefix string) bool {
			return strings.HasPrefix(action, prefix)
		})
	}
	rapid.Check(t, func(t *rapid.T) {
		action := rapid.StringMatching(`[a-z_]{1,12}(\.[a-z_]{1,12})?`).Filter(outsideSystemNamespaces).Draw(t, "action")

		assert.False(t, systemevent.ReservedAction(action))
	})
}
