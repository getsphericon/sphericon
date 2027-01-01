package automations

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// State is where an Automation is in its life, as the list shows it: a draft until it is first
// published, then active or inactive (docs/standards/ui.md, "Status and its details").
type State string

const (
	// StateDraft is an Automation never published: it has no live version.
	StateDraft State = "draft"
	// StateActive is a published Automation that enrolls Contacts.
	StateActive State = "active"
	// StateInactive is a published Automation that enrolls nobody.
	StateInactive State = "inactive"
)

// Sort is what the list is ordered by.
type Sort string

const (
	// SortUpdatedAt orders by the last change.
	SortUpdatedAt Sort = "updatedAt"
	// SortCreatedAt orders by creation.
	SortCreatedAt Sort = "createdAt"
	// SortName orders by name.
	SortName Sort = "name"
)

// ListFilter narrows and orders the Automation list; the zero value is the kept Automations,
// ascending by id (ADR 0342).
type ListFilter struct {
	// Archived lists the archived Automations instead of the kept ones.
	Archived bool
	// Search keeps the Automations whose name contains it, ignoring case.
	Search string
	// States keeps the Automations in one of them; empty keeps every one.
	States []State
	// SendsEmail keeps the Automations that SendEmail lets through.
	SendsEmail bool
	// Sort is what the list is ordered by; empty is the id, the catalogue's order (ADR 0342).
	Sort Sort
	// Direction of the order; empty is ascending by id, the newest first by a time, A to Z by name.
	Direction pagination.Direction
}

// where is the predicate of the State.
func (s State) where() predicate.Automation {
	switch s {
	case StateDraft:
		return automation.Not(automation.HasLiveVersion())
	case StateActive:
		return automation.ActivityStateEQ(definitionstate.ActivityStateActive)
	case StateInactive:
		return automation.And(automation.ActivityStateEQ(definitionstate.ActivityStateInactive), automation.HasLiveVersion())
	}
	return automation.Or()
}

// terms is the ORDER BY of the filter. The id breaks every tie in the same direction, so a page is
// stable, and the creation order is the id's.
func (f ListFilter) terms() []automation.OrderOption {
	dir := f.Direction
	if dir == "" {
		dir = pagination.Desc
		if f.Sort == "" || f.Sort == SortName {
			dir = pagination.Asc
		}
	}
	term := sql.OrderAsc()
	if dir == pagination.Desc {
		term = sql.OrderDesc()
	}
	id := automation.ByID(term)
	if f.Sort == SortName {
		return []automation.OrderOption{automation.ByName(term), id}
	}
	if f.Sort == "" || f.Sort == SortCreatedAt {
		return []automation.OrderOption{id}
	}
	return []automation.OrderOption{automation.ByUpdatedAt(term), id}
}

// List returns one page of the Workspace's Automations that f lets through, in its order: the kept
// ones, or with Archived the archived ones. Each comes with what the list shows beside it (Listed),
// read for the page in a bounded number of queries.
func (m *Module) List(ctx context.Context, s *scoped.Scoped, p pagination.Params, f ListFilter) (pagination.Page[Listed], error) {
	page, err := pagination.List(ctx, p, listQuery(s, f).Order(f.terms()...))
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	return m.listing(ctx, s, page)
}

// listQuery is the Automations f lets through, with their versions.
func listQuery(s *scoped.Scoped, f ListFilter) *ent.AutomationQuery {
	q := s.Automation().Query()
	if f.Archived {
		q = s.Automation().QueryArchived()
	}
	if f.Search != "" {
		q = q.Where(automation.NameContainsFold(f.Search))
	}
	if f.SendsEmail {
		q = q.Where(SendsEmail())
	}
	if len(f.States) > 0 {
		q = q.Where(automation.Or(lo.Map(f.States, func(s State, _ int) predicate.Automation { return s.where() })...))
	}
	return q.WithLiveAndDraftVersions()
}

// emailStep is the SQL/JSON path of an email step in a version's Steps: any object of the document,
// at any depth, whose type is email. Only a Step carries a `type` (automationstep.Step), so it finds
// the email steps of the root path and of every path of its forks, as automationstep.All walks them.
const emailStep = `$.** ? (@.type == "email")`

// SendsEmail is the predicate of an Automation whose live version has an email step in any of its
// paths: a draft sends nothing until it is published, and an Automation never published sends
// nothing at all.
func SendsEmail() predicate.Automation {
	return automation.HasLiveVersionWith(versionHasEmailStep)
}

// HasPriorMarketingEmailArming includes superseded versions because they were published once, and
// also includes the versions of paused and archived Automations.
func (m *Module) HasPriorMarketingEmailArming(ctx context.Context, s *scoped.Scoped) (bool, error) {
	exists, err := s.AutomationVersion().Query().Where(publishedVersions(), versionHasEmailStep).Exist(ctx)
	return exists, err
}

func publishedVersions() predicate.AutomationVersion {
	//nolint:forbidigo // The live and draft helpers do not include superseded versions in publication history.
	return automationversion.PublicationStateIn(definitionstate.PublicationStateLive, definitionstate.PublicationStateSuperseded)
}

var versionHasEmailStep = versionStepsMatch(emailStep)

// versionEnrollsInto is the predicate of a version with an Enroll step naming the Automation id, in
// any of its paths, as emailStep finds the email steps.
func versionEnrollsInto(id int64) predicate.AutomationVersion {
	return versionStepsMatch(fmt.Sprintf(`$.** ? (@.type == "enroll" && @.automationId == %d)`, id))
}

// versionStepsMatch is the predicate of a version whose Steps document holds what the SQL/JSON path
// finds.
func versionStepsMatch(path string) predicate.AutomationVersion {
	return func(s *sql.Selector) {
		// raw sql: ent has no SQL/JSON path predicate; the path is a bound argument.
		s.Where(sql.P(func(b *sql.Builder) {
			b.WriteString("jsonb_path_exists(").Ident(s.C(automationversion.FieldSteps)).
				WriteString(", ").Arg(path).WriteString("::jsonpath)")
		}))
	}
}

// KeptEmailSender reports whether the Workspace has an unarchived Automation of the id that
// SendsEmail lets through: the Automations a member may record an opt-out of from a Contact's page,
// as the list with SendsEmail offers them.
func (m *Module) KeptEmailSender(ctx context.Context, s *scoped.Scoped, id int64) (bool, error) {
	found, err := s.Automation().Query().Where(automation.ID(id), SendsEmail()).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("look up the automation: %w", err)
	}
	return found, nil
}
