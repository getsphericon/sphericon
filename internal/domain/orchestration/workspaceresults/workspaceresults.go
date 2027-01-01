// Package workspaceresults is the Results list of a Workspace (ADR 0404): at most
// workspaceresultsbounds.WorkspaceResultsMaxItems Results, each a name and an Event matcher, in the
// order the Workspace sets. The matcher is checked as an Automation's goal is (conditioncheck), for
// the use systemevent.UseResult. A Result is Definition use of each Tag and Custom field its matcher
// names (workspaceresultsuse), so every write of the list takes the Workspace's lock (ADR 0099).
// Every surface goes through this module, so each refuses the same.
//
// The module keeps the Result credits too: what links a Result and an Event to the message whose
// click earned it (Credit), and the figures the reports read of them.
package workspaceresults

import (
	"context"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspaceresult"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/conditioncheck"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Domain errors returned by Module. Callers match with errors.Is.
var (
	// ErrNotFound: no such Result in this Workspace.
	ErrNotFound = validation.NotFound("workspaceresults: result not found", i18n.ErrorsResultNotFound)
	// ErrRevisionChanged: the update was made on a revision the Result has moved past (ADR 0119).
	ErrRevisionChanged = validation.Conflict("workspaceresults: result changed since it was read", i18n.ErrorsResultRevisionChanged).Coded(validation.CodeRevisionChanged)
	// ErrNameTaken: a Result of the list already has the name (Args "Name").
	ErrNameTaken = validation.ConflictField(fieldname.Name, "workspaceresults: name taken", i18n.ErrorsResultNameTaken)
	// ErrListFull: the list holds as many Results as it may (Args "Max").
	ErrListFull = validation.ConflictField(fieldname.Name, "workspaceresults: list is full", i18n.ErrorsResultListFull).Coded(validation.CodeInvalidState)
	// ErrInvalidMatcher: the matcher's selection is no Result's, or its filter does not read or
	// names a Tag or a Custom field the Workspace lacks.
	ErrInvalidMatcher = validation.Refuse("workspaceresults: invalid matcher", i18n.ErrorsResultMatcherInvalid)
	// ErrUnknownReference: the matcher's filter names a Broadcast, an Automation or an On-site form the
	// Workspace does not have (ADR 0153).
	ErrUnknownReference = validation.InvalidReference("workspaceresults: unknown reference", i18n.ErrorsResultReferenceUnknown).Coded(validation.CodeInvalidReference)
	// ErrOrderChanged: a new order that does not name every Result of the list once: the list
	// changed since the caller read it.
	ErrOrderChanged = validation.Conflict("workspaceresults: the list changed since it was read", i18n.ErrorsResultOrderChanged).Coded(validation.CodeRevisionChanged)
)

// words refuse a Result's matcher.
var words = condition.Words{Invalid: ErrInvalidMatcher, UnknownReference: ErrUnknownReference}

var constraints = db.Declare(
	db.Refusal("workspace_results_workspace_id_name", ErrNameTaken),
	db.Fault("result_credits_workspace_id_event_id_result_id", "a credit is written with ON CONFLICT DO NOTHING on it"),
	db.Fault("result_recounts_workspace_id_result_id", "a run is written under the Workspace's lock, after the one before it is removed"),
)

// Module reads and writes the Results list. It holds no client: every call takes the Workspace's
// scoped client (ADR 0017).
type Module struct {
	bus      *events.Bus
	checks   *conditioncheck.Module
	messages *outboundmessages.Messages
	orders   *orders.Module
	revenues *orders.Revenues
	now      func() time.Time
}

// New builds the module over the condition module, which checks a Result's matcher, and the Orders, whose Attribution
// window a Result's credit is looked for in, among the clicks of the Outbound messages.
// revenues reads the Orders' periods of the Control group report, which this module adds its Results
// to. now is the clock a withdrawal is recorded by.
func New(bus *events.Bus, conditions *condition.Module, o *orders.Module, revenues *orders.Revenues, now func() time.Time) *Module {
	return &Module{bus: bus, checks: conditioncheck.New(conditions), messages: outboundmessages.NewMessages(), orders: o, revenues: revenues, now: now}
}

// List returns the Workspace's Results in the list's order.
func (m *Module) List(ctx context.Context, s *scoped.Scoped) ([]*ent.WorkspaceResult, error) {
	return ordered(s.WorkspaceResult().Query()).All(ctx)
}

// Get returns one Result. An unknown id is ErrNotFound.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped, id int64) (*ent.WorkspaceResult, error) {
	row, err := s.WorkspaceResult().Query().Where(workspaceresult.ID(id)).WithRecounts().Only(ctx)
	return row, db.NotFoundAs(err, ErrNotFound)
}

// Suggestions returns the goals of the kept Automations, live and draft, that may be added to the
// list, in Automation order, each once: those a Result may name and the list does not hold.
func (m *Module) Suggestions(ctx context.Context, s *scoped.Scoped) ([]eventmatcher.Matcher, error) {
	listed, err := m.List(ctx, s)
	if err != nil {
		return nil, err
	}
	seen := lo.Map(listed, func(r *ent.WorkspaceResult, _ int) eventmatcher.Matcher { return r.Matcher })
	automations, err := s.Automation().Query().WithLiveAndDraftVersions().Order(ent.Asc(automation.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	out := []eventmatcher.Matcher{}
	for _, a := range automations {
		for _, v := range versioneddefinition.Versions(a) {
			if v.Goal == nil {
				continue
			}
			goal, err := checked(*v.Goal)
			if validation.IsRefusal(err) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if !slices.ContainsFunc(seen, func(o eventmatcher.Matcher) bool { return conditioncheck.Same(o, goal) }) {
				seen, out = append(seen, goal), append(out, goal)
			}
		}
	}
	return out, nil
}

// ordered is the Results of q in the list's order, each with the run over the past it may have under
// way (Counting).
func ordered(q *ent.WorkspaceResultQuery) *ent.WorkspaceResultQuery {
	return q.WithRecounts().Order(ent.Asc(workspaceresult.FieldPosition, workspaceresult.FieldID))
}

// checked is the matcher in its stored form, or why it is no Result's. It reads nothing of the
// Workspace.
func checked(matcher eventmatcher.Matcher) (eventmatcher.Matcher, error) {
	matcher = matcher.Normalized()
	if refused := conditioncheck.Shape(matcher, systemevent.UseResult); refused != nil {
		return matcher, refused.In(words, fieldname.Matcher)
	}
	return matcher.Frozen(), nil
}

// checkNames refuses a matcher whose filter names what the Workspace lacks.
func (m *Module) checkNames(ctx context.Context, s *scoped.Scoped, matcher eventmatcher.Matcher) error {
	refused, err := m.checks.Matcher(ctx, s, matcher)
	if err != nil {
		return err
	}
	if refused != nil {
		return refused.In(words, fieldname.Matcher)
	}
	return nil
}
