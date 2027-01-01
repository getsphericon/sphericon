package rules

import (
	"context"
	"fmt"
	"strings"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// Firings reads the Rule Firings for the modules that act on them: the Automations ask which Event
// the Firing whose Enroll Action made an Enrollment fired on, which never ends that Enrollment (ADR
// 0133).
type Firings struct{}

// NewFirings builds the reader. It needs nothing: every question reads in the scope it is given.
func NewFirings() *Firings { return &Firings{} }

// SourceOf is the source id of the Event the Firing fired on, "" when the Workspace has no such
// Firing any more (an Erasure removed it with its Contact).
func (f *Firings) SourceOf(ctx context.Context, s *scoped.Scoped, firingID int64) (string, error) {
	firing, err := s.RuleFiring().Query().Where(rulefiring.ID(firingID)).Only(ctx)
	if ent.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read rule firing %d: %w", firingID, err)
	}
	return firing.SourceID, nil
}

// Match the Action names shown in run history and their stored types. A run can have several
// results: any matching result includes the run once, with all its results.
func resultActionContains(search string) predicate.RuleFiring {
	names := map[ruleaction.Type]string{
		ruleaction.ApplyTag:     "Apply tag",
		ruleaction.RemoveTag:    "Remove tag",
		ruleaction.Enroll:       "Enroll in automation",
		ruleaction.HTTP:         "Call a URL",
		ruleaction.Notify:       "Notify members",
		ruleaction.SetField:     "Set field",
		ruleaction.RecordOptOut: "Record opt-out",
	}
	needle := strings.ToLower(search)
	return func(s *sql.Selector) {
		var matches []*sql.Predicate
		for kind, name := range names {
			if strings.Contains(strings.ToLower(name), needle) || strings.Contains(string(kind), needle) {
				matches = append(matches, sqljson.ValueContains(rulefiring.FieldResults, []map[string]ruleaction.Type{{"type": kind}}))
			}
		}
		if len(matches) == 0 {
			s.Where(sql.False())
			return
		}
		s.Where(sql.Or(matches...))
	}
}
