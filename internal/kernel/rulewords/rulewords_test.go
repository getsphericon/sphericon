package rulewords_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/rulewords"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// A row keeps its words past the release that wrote them: the English is the row's own, and so is
// what a reader is told of a message the catalog no longer has.
func TestDetailFallsBackToTheRowsOwnWords(t *testing.T) {
	gone := ruleaction.Result{Detail: "the row's words", Words: json.RawMessage(`{"key":"errors.no_longer_there"}`)}
	nested := ruleaction.Result{Detail: "the row's words", Words: json.RawMessage(`{"parts":[{"key":"errors.no_longer_there"}]}`)}
	kept := ruleaction.Result{Detail: "as it was written", Words: json.RawMessage(`{"key":"errors.contact_not_found"}`)}

	assert.Equal(t, "the row's words", rulewords.Detail(gone, i18n.Russian))
	assert.Equal(t, "the row's words", rulewords.Detail(nested, i18n.Russian))
	assert.Equal(t, "as it was written", rulewords.Detail(kept, i18n.English))
	assert.Equal(t, i18n.TIn(i18n.Russian, i18n.ErrorsContactNotFound, nil), rulewords.Detail(kept, i18n.Russian))
}
