package schema

import (
	"strings"

	"entgo.io/ent/dialect/entsql"
)

// WithFormatCheck is a with a CHECK constraint, named <table>_<column>_format, that keeps column in
// the form its owner normalises it to: pattern is the normaliser's own (a phone's E.164, a domain's
// punycode), so the owner and the database read the same rule, and a write that skipped the
// normaliser fails loudly instead of storing a second spelling of one key (ADR 0107). A NULL passes.
func WithFormatCheck(a entsql.Annotation, column, pattern string) entsql.Annotation {
	if a.Checks == nil {
		a.Checks = map[string]string{}
	}
	a.Checks[a.Table+"_"+column+"_format"] = column + " ~ '" + strings.ReplaceAll(pattern, "'", "''") + "'"
	return a
}

// currencyPattern is an ISO 4217 code in capitals, the form internal/kernel/money reads.
const currencyPattern = `^[A-Z]{3}$`
