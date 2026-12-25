// Package rulewords words the Result of a Rule's Action that the app words itself.
package rulewords

import (
	"encoding/json"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// Said is the Result of an Action that ended with status for the reason words says.
func Said(status ruleaction.Outcome, words i18n.Text) ruleaction.Result {
	stored := i18n.Store(words)
	// A Stored text holds strings and numbers only, which always marshal.
	return ruleaction.Result{Status: status, Detail: stored.In(i18n.English), Words: lo.Must(json.Marshal(stored))}
}

// Detail is the Result's Detail as a reader of l is told it.
func Detail(r ruleaction.Result, l i18n.Language) string {
	var words i18n.Stored
	if len(r.Words) == 0 || json.Unmarshal(r.Words, &words) != nil {
		return r.Detail
	}
	return words.In(l)
}
