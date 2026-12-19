// Package rules is the Rule module (ADR 0054): a stateless reaction to an Event. When any of a
// Rule's Trigger events is recorded for a Contact and its Condition holds, its Actions run at
// once, in order. The module writes and validates Rules, evaluates an Event against the active
// ones (Evaluate, the entry both the evaluation job and the tests call, no queue needed) and runs
// a Firing's Actions (Runner.Run), including its pending HTTP Actions (ExecuteHTTP).
//
// It takes a *ent.Scoped on every call and holds no database client. It runs a tag Action through
// the Contacts and maps every Action's outcome to the Result its Firing stores; an Enroll Action is
// done by an Enroller the caller supplies (internal/jobs), since the Automations import the Rules.
// A pending HTTP Action is executed through the module, with the queue adapter supplying the
// protected transport and attempt information.
package rules

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/rule"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/ruleversion"
	"github.com/getsphericon/sphericon/ent/ruleversiontrigger"
	"github.com/getsphericon/sphericon/ent/topic"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations/enrollmenttarget"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/messagesenders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reactions"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jsonvalue"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The fixed caps on a Rule (ADR 0054). There is none on the number of Rules.
const (
	// MaxActions is how many Actions one Rule may run.
	MaxActions = 20
	// MaxConditionNodes is how many nodes (groups and leaves, nested ones included) a Condition
	// may have.
	MaxConditionNodes = 50
)

// MaxHTTPActionsPerRule keeps one Rule from queueing an unbounded number of outbound calls.
const MaxHTTPActionsPerRule = 5 // Counts a Rule's http Actions among its Actions, which the contract cannot bound by type

// Domain errors returned by Module. Callers match with errors.Is.
var (
	// ErrInvalid: the Rule does not fit the rules of a Rule (no Trigger event, an unknown
	// Action, a Condition that does not parse or does not fit the Contact schema). The wrapped
	// message is safe to show to the author. A refusal of one Action's field is reported under that
	// field, which places it in its Action, so its message does not number the Action again.
	ErrInvalid = validation.Refuse("rules: invalid rule", i18n.ErrorsRuleInvalid)
	// ErrActionTagRequired: a tag Action without a tag, reported under that Action's tag.
	ErrActionTagRequired = validation.Refuse("rules: a tag action needs a tag", i18n.ErrorsRuleActionTagRequired)
	// ErrActionAutomationRequired: an enroll Action without an Automation, reported under that
	// Action's automationId.
	ErrActionAutomationRequired = validation.Refuse("rules: an enroll action needs an automation", i18n.ErrorsRuleActionAutomationRequired)
	// ErrNotFound: no such Rule in this Workspace.
	ErrNotFound = validation.NotFound("rules: rule not found", i18n.ErrorsRuleNotFound)
	// ErrEventNotFound: no such Event in this Workspace (a dry run reads a stored Event).
	ErrEventNotFound = validation.NotFound("rules: event not found", i18n.ErrorsEventNotFound)
	// ErrNothingToPublish: the Rule has neither a draft nor a live version.
	ErrNothingToPublish = validation.Conflict("rules: nothing to publish", i18n.ErrorsRuleNothingToPublish)
	// ErrNothingToRevert: the Rule has no draft above a live version. A Rule never published has
	// only its draft, which is its whole definition, so it has nothing to revert either.
	ErrNothingToRevert = validation.Conflict("rules: nothing to revert", i18n.ErrorsRuleNothingToRevert)
	// ErrRevisionChanged is an edit, Publish or Revert made on a revision the Rule has moved past
	// (ADR 0119): someone changed it since the editor read it. Nothing is written.
	ErrRevisionChanged = validation.Conflict("rules: rule changed since it was read", i18n.ErrorsRuleRevisionChanged).Coded(validation.CodeRevisionChanged)
	// ErrUnknownSender: an event filter of a Rule names a Broadcast or an Automation the Workspace
	// does not have (ADR 0153), an unknown reference. The message names the test's path and the id.
	ErrUnknownSender = validation.InvalidReference("rules: unknown sender", i18n.ErrorsRuleSenderUnknown)
)

// EnrollInput is an Enroll Action of a Firing: the Automation it names, the Firing's Contact, the
// Firing and the source id of the Event the Rule fired on.
type EnrollInput struct {
	AutomationID int64
	ContactID    int64
	FiringID     int64
	SourceID     string
}

// Enrollment is what an Enroll Action made: whether the Contact was enrolled and, when it was not,
// why, as the Firing records it (SkipDetail).
type Enrollment struct {
	Enrolled   bool
	SkipDetail string
}

// Enroller does a Rule's Enroll Action: it enrolls the Contact in the Automation. The Automations
// import the Rules, so the job runner fills it (internal/jobs, with the Step execution) and hands it
// to NewRunner. Its error is mapped like a tag Action's (actionResult).
type Enroller interface {
	Enroll(ctx context.Context, s *ent.Scoped, in EnrollInput) (Enrollment, error)
}

// OptOutInput is a Record opt-out Action of a Firing: the Firing's Contact, the Channel of the
// Destination that opts out and the Sending source it leaves.
type OptOutInput struct {
	ContactID int64
	Channel   channels.Channel
	Source    sendingsource.Source
}

// OptOutOutcome is what a Record opt-out Action did: whether the Contact had a Destination on the
// Channel to record it for. An opt-out that already stood is a success like any other.
type OptOutOutcome struct {
	NoDestination bool
}

// OptOuter does a Rule's Record opt-out Action (ADR 0277): it records the Unsubscribe through the one
// use case that records one by hand. That use case imports the Automations, which import the Rules,
// so the job runner fills it (internal/jobs) and hands it to NewRunner, as it does the Enroller. Its
// error is mapped like a tag Action's (actionResult).
type OptOuter interface {
	OptOut(ctx context.Context, s *ent.Scoped, in OptOutInput) (OptOutOutcome, error)
}

// Module is the one place a Rule is written, validated, evaluated and run.
type Module struct {
	cipher *secrets.Cipher
	bus    *events.Bus
	life   *versioneddefinition.Lifecycle[ent.Rule, ent.RuleVersion, UpdateInput, definition]
	// conditions compiles a Rule's Condition.
	conditions *condition.Module
	// tags changes a Contact's Tags for a tag Action.
	tags         *contacts.Module
	tagCatalogue *tags.Module
	// senders answers for the Broadcasts and Automations an event test's filter names.
	senders *messagesenders.Module
	// client makes the call of an http Action.
	client webhook.Doer
	// hosts confirms the hosts a Publish approves, and marks those of a review new (ADR 0132).
	hosts *knownhosts.Module
	// notify does a notify Action and checks its Members and text.
	notify *notifies.Module
	// now is the Instance clock a condition's relative date counts back from, a Firing completes
	// by and an http Action's call is signed and retried by.
	now func() time.Time
}

// New builds the Rules module. The cipher seals an http Action's secrets; the bus runs a Firing
// and the job that executes it in one transaction, and each move of a Rule's definition
// (internal/domain/orchestration/versioneddefinition); people is the Contacts module a tag Action changes a
// Contact's Tags through; hosts is the Known hosts a Publish confirms and a review reads (ADR
// 0132); client is the protected HTTP client an http Action calls through (ADR 0039). now is the
// Instance clock; notify is the Notify module a notify Action is checked and run by.
func New(cipher *secrets.Cipher, bus *events.Bus, people *contacts.Module, hosts *knownhosts.Module, notify *notifies.Module, client webhook.Doer, now func() time.Time) *Module {
	m := &Module{cipher: cipher, bus: bus, tags: people, tagCatalogue: tags.New(), client: client, now: now, conditions: condition.New(now), senders: messagesenders.New(),
		hosts: hosts, notify: notify}
	m.life = versioneddefinition.New(bus, versioned{m: m}, approvalOf(m), versioneddefinition.Errors{
		NotFound:         ErrNotFound,
		NothingToPublish: ErrNothingToPublish,
		NothingToRevert:  ErrNothingToRevert,
		RevisionChanged:  ErrRevisionChanged,
	}, now)
	return m
}

// CreateInput is a new Rule, always inactive: its definition is the draft, version 1.
type CreateInput struct {
	Name          string
	TriggerEvents []eventmatcher.Matcher
	// Condition is the tree; nil is the empty group, which matches every Contact.
	Condition *conditiontree.Rule
	Actions   []ruleaction.Action
}

// UpdateInput changes a Rule; nil fields are left as they are. The name is the Rule's own; the
// Trigger events, Condition and Actions write the draft, and the ones left out keep the draft's,
// else the live version's.
type UpdateInput struct {
	// Revision is the one the edit was made on (ADR 0119); nil names none, and the last write wins
	// (ADR 0205).
	Revision      *int64
	Name          *string
	TriggerEvents *[]eventmatcher.Matcher
	Condition     *conditiontree.Rule
	Actions       *[]ruleaction.Action
}

// definition is the content of a Rule version as stored: its Trigger events, its Condition and its
// Actions.
type definition struct {
	triggers  []eventmatcher.Matcher
	condition conditiontree.Rule
	actions   []ruleaction.Action
}

// equal compares the documents by value (ADR 0169): a Condition spelled with its keys in another
// order is the same Condition.
func (d definition) equal(o definition) bool {
	return jsonvalue.Same(d.triggers, o.triggers) && jsonvalue.Same(d.condition, o.condition) && jsonvalue.Same(d.actions, o.actions)
}

func definitionOf(v *ent.RuleVersion) definition {
	return definition{triggers: TriggerMatchers(v), condition: v.Condition, actions: v.Actions}
}

// Create validates and stores an inactive Rule whose definition is its draft, version 1.
func (m *Module) Create(ctx context.Context, s *ent.Scoped, in CreateInput) (*ent.Rule, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	in.Name = name
	owner := func(ctx context.Context, ts *ent.Scoped) (int64, error) {
		r, err := ts.Rule().Create().SetName(in.Name).SetActivityState(rule.ActivityStateInactive).Save(ctx)
		if err != nil {
			return 0, err
		}
		return r.ID, nil
	}
	return m.life.Create(ctx, s, owner, UpdateInput{TriggerEvents: &in.TriggerEvents, Condition: in.Condition, Actions: &in.Actions})
}

// Update changes a Rule's name, and writes its Trigger events, Condition and Actions to the draft
// (ADR 0065, internal/domain/orchestration/versioneddefinition), validated as Create validates: the live version is
// never rewritten, so an edit changes what the Rule does only once it is published. The draft is
// rewritten in place; a Rule with none gets one, the version above the newest. A definition equal
// to the one it starts from stores nothing. The activity state is untouched.
func (m *Module) Update(ctx context.Context, s *ent.Scoped, id int64, in UpdateInput) (*ent.Rule, error) {
	name, err := validation.NameOpt(in.Name)
	if err != nil {
		return nil, err
	}
	in.Name = name
	return m.life.Edit(ctx, s, id, versioneddefinition.EditInput[ent.Rule, ent.RuleVersion, UpdateInput]{Revision: in.Revision, Name: in.Name, Edit: in})
}

// versioned is the Rule's part of the lifecycle (versioneddefinition.Definition).
type versioned struct{ m *Module }

func (versioned) Store(s *ent.Scoped) ent.VersionedStore[ent.Rule, ent.RuleVersion] {
	return s.Rule().VersionedStore(withTriggers)
}

func (versioned) Equal(v *ent.RuleVersion, def definition) bool { return def.equal(definitionOf(v)) }

func (versioned) Write(ctx context.Context, l *ent.WorkspaceLocked, id int64, number int, draft *ent.RuleVersion, def definition) (int64, error) {
	if draft != nil {
		return draft.ID, rewrite(ctx, l, draft, def)
	}
	v, err := saveVersion(ctx, l, id, number, def)
	if err != nil {
		return 0, err
	}
	return v.ID, nil
}

// Merge lays the fields of an edit over the version it starts from (nil for a new Rule) and
// validates what it changes, under the Workspace lock. An http Action that names one of the base's
// Actions by ID keeps the secrets it does not resend.
func (v versioned) Merge(ctx context.Context, l *ent.WorkspaceLocked, base *ent.RuleVersion, in UpdateInput) (definition, error) {
	m := v.m
	s := l.Scope()
	def := definition{condition: conditiontree.Rule{Group: conditiontree.Empty()}, actions: []ruleaction.Action{}}
	var stored []ruleaction.Action
	if base != nil {
		def, stored = definitionOf(base), base.Actions
	}
	if in.TriggerEvents != nil {
		triggers, err := m.cleanTriggers(ctx, s, *in.TriggerEvents)
		if err != nil {
			return definition{}, err
		}
		def.triggers = triggers
	}
	if in.Condition != nil {
		if err := m.validateCondition(ctx, s, *in.Condition); err != nil {
			return definition{}, err
		}
		def.condition = *in.Condition
	}
	if in.TriggerEvents != nil || in.Condition != nil {
		if err := checkTriggerProperties(def.condition, def.triggers); err != nil {
			return definition{}, err
		}
	}
	if in.Actions != nil {
		actions, err := m.storedActions(*in.Actions, stored)
		if err != nil {
			return definition{}, err
		}
		if err := requireAutomations(ctx, l, *in.Actions); err != nil {
			return definition{}, err
		}
		if err := m.checkNotifies(ctx, s, actions, false); err != nil {
			return definition{}, err
		}
		if err := m.checkSetFields(ctx, s, actions); err != nil {
			return definition{}, err
		}
		if err := m.requireOptOutSources(ctx, s, actions); err != nil {
			return definition{}, err
		}
		def.actions = actions
	}
	return def, nil
}

// The unique constraints of the Rule's tables (ADR 0106): no client can break them.
var _ = db.Declare(
	db.Fault("rule_versions_workspace_id_rule_id_version",
		"a version's number is the next after the newest, read under the Workspace lock (versioneddefinition)"),
	db.Fault("rule_versions_one_live",
		"a version goes live only in the move fenced by the owner's revision, which supersedes the live one first (versioneddefinition)"),
	db.Fault("rule_versions_one_draft",
		"a draft is made only when the owner has none, in a move fenced by the owner's revision (versioneddefinition)"),
	db.Fault("rulefiring_workspace_id_rule_id_source_id", "a Firing is written with ON CONFLICT DO NOTHING: an Event fires a Rule once"),
	db.Fault("ruleversiontrigger_workspace_id_version_id_action", "a version's Trigger events are written once, without repeats (cleanTriggers)"),
)

// saveVersion stores a new version of the Rule with its Trigger events, under the Workspace lock:
// it is Definition use of the Tags and Custom fields it names (ADR 0108).
func saveVersion(ctx context.Context, l *ent.WorkspaceLocked, ruleID int64, number int, def definition) (*ent.RuleVersion, error) {
	v, err := l.RuleVersion().Create().
		SetRuleID(ruleID).
		SetVersion(number).
		SetPublicationState(ruleversion.PublicationStateDraft).
		SetCondition(def.condition).
		SetActions(def.actions).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return v, saveTriggers(ctx, l.Scope(), v.ID, def.triggers)
}

// rewrite replaces the definition of a draft in place, under the Workspace lock as saveVersion: no
// Firing ever stands on a draft.
func rewrite(ctx context.Context, l *ent.WorkspaceLocked, draft *ent.RuleVersion, def definition) error {
	if err := l.RuleVersion().UpdateOneID(draft.ID).SetCondition(def.condition).SetActions(def.actions).Exec(ctx); err != nil {
		return err
	}
	if _, err := l.RuleVersionTrigger().Delete().Where(ruleversiontrigger.VersionID(draft.ID)).Exec(ctx); err != nil {
		return err
	}
	return saveTriggers(ctx, l.Scope(), draft.ID, def.triggers)
}

// Get returns one Rule of the Workspace with its live and draft versions, a deleted one too (kept
// for its Firings, DiscardedAt set), so its Firings stay readable (ADR 0098).
func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (*ent.Rule, error) {
	r, err := withVersions(s.Rule().QueryWithDiscarded().Where(rule.ID(id))).Only(ctx)
	return r, db.NotFoundAs(err, ErrNotFound)
}

// Page returns one page of the Workspace's Rules with their live and draft versions, newest first
// with the id as the tiebreaker (ADR 0222). A cursor no page handed out is pagination.ErrBadCursor.
func (m *Module) Page(ctx context.Context, s *ent.Scoped, p pagination.NewestParams, search string) (pagination.NewestPage[*ent.Rule], error) {
	return pagination.ReadNewest(ctx, listQuery(s, ListFilter{Search: search}), p, func(r *ent.Rule) pagination.Newest { return pagination.NewestOf(r.CreatedAt, r.ID) })
}

// withVersions loads a Rule's live and draft versions with their Trigger events.
func withVersions(q *ent.RuleQuery) *ent.RuleQuery {
	return q.WithLiveAndDraftVersions(withTriggers)
}

func withTriggers(q *ent.RuleVersionQuery) { q.WithTriggers(byAction) }

// Delete discards a Rule, whether or not it has fired (ADR 0098, ADR 0100), through
// internal/domain/orchestration/versioneddefinition: its conditional write deactivates it and discards it, so it
// never fires again, and it leaves the lists for good with its versions and Firings kept; Get still
// reads it. Deleting a deleted Rule changes nothing.
func (m *Module) Delete(ctx context.Context, s *ent.Scoped, id int64) error {
	return m.life.Discard(ctx, s, id)
}

// Publish makes the Rule's draft its live version and the Rule active (ADR 0065); with no draft,
// it makes the live version active again. An inactive Rule reacts to the Events recorded from now
// on (it never replays history); a Rule already active keeps its activation time, so publishing a
// draft drops no Event recorded meanwhile. It is send-class: the surfaces gate it by the publish
// scope. A draft with no Actions does nothing, so it is refused (ErrInvalid), as is one that
// enrolls in an Automation that is gone; a Rule with neither draft nor live version has nothing to
// publish (ErrNothingToPublish). The old live version stays, with its Firings, as history.
func (m *Module) Publish(ctx context.Context, s *ent.Scoped, id, revision int64) (*ent.Rule, error) {
	return m.life.Publish(ctx, s, id, revision)
}

// Publishable refuses a version that cannot run: one with no Actions, or with an enroll Action
// whose Automation is gone.
func (v versioned) Publishable(ctx context.Context, l *ent.WorkspaceLocked, _ *ent.Rule, ver *ent.RuleVersion) error {
	if len(ver.Actions) == 0 {
		return ErrInvalid.Reason("actions", "a rule needs at least one action to be published", "")
	}
	if err := requireAutomations(ctx, l, ver.Actions); err != nil {
		return err
	}
	if _, err := v.m.cleanTriggers(ctx, l.Scope(), TriggerMatchers(ver)); err != nil {
		return err
	}
	if err := checkTriggerProperties(ver.Condition, TriggerMatchers(ver)); err != nil {
		return err
	}
	return v.m.checkNotifies(ctx, l.Scope(), ver.Actions, true)
}

// Revert drops the Rule's draft: its live version is again the latest (ADR 0065). It is
// authoring, and an audited write of the Rule. A Rule with no draft, or one never published
// (whose draft is its whole definition), has nothing to revert (ErrNothingToRevert).
func (m *Module) Revert(ctx context.Context, s *ent.Scoped, id int64, revision *int64) (*ent.Rule, error) {
	return m.life.Revert(ctx, s, id, revision)
}

// Deactivate makes a Rule inactive: it stops firing, and keeps its live version. Deactivating an
// inactive Rule leaves it as it is. It is authoring: it can only stop a Rule, never start one.
func (m *Module) Deactivate(ctx context.Context, s *ent.Scoped, id int64) (*ent.Rule, error) {
	return m.life.Deactivate(ctx, s, id)
}

// FiringsFilter names the Rule and the optional Event and Action to find in its history.
type FiringsFilter struct {
	RuleID int64
	Event  string
	Search string
}

// Firings returns one page of a Rule's Firings, newest first, a deleted Rule's too.
func (m *Module) Firings(ctx context.Context, s *ent.Scoped, p pagination.Params, f FiringsFilter) (pagination.Page[*ent.RuleFiring], error) {
	q, err := m.firingsQuery(ctx, s, f)
	if err != nil {
		return pagination.Page[*ent.RuleFiring]{}, err
	}
	return pagination.List(ctx, p, q.Order(ent.Desc(rulefiring.FieldID)))
}

// FiringsPage is Firings read by cursor (ADR 0222): one page of a Rule's Firings, newest first with
// the id as the tiebreaker, a deleted Rule's too. A cursor no page handed out is
// pagination.ErrBadCursor.
func (m *Module) FiringsPage(ctx context.Context, s *ent.Scoped, p pagination.NewestParams, f FiringsFilter) (pagination.NewestPage[*ent.RuleFiring], error) {
	q, err := m.firingsQuery(ctx, s, f)
	if err != nil {
		return pagination.NewestPage[*ent.RuleFiring]{}, err
	}
	return pagination.ReadNewest(ctx, q, p, func(r *ent.RuleFiring) pagination.Newest { return pagination.NewestOf(r.CreatedAt, r.ID) })
}

// firingsQuery is the Firings f lets through; the Rule's own error when it is unknown.
func (m *Module) firingsQuery(ctx context.Context, s *ent.Scoped, f FiringsFilter) (*ent.RuleFiringQuery, error) {
	if _, err := m.Get(ctx, s, f.RuleID); err != nil {
		return nil, err
	}
	q := s.RuleFiring().Query().Where(rulefiring.RuleID(f.RuleID))
	if f.Event != "" {
		q.Where(rulefiring.ActionEQ(f.Event))
	}
	if search := strings.TrimSpace(f.Search); search != "" {
		q.Where(resultActionContains(search))
	}
	return q, nil
}

// Triggers returns the actions for callers that display or compare them as names.
func Triggers(v *ent.RuleVersion) []string {
	return lo.Map(v.Edges.Triggers, func(t *ent.RuleVersionTrigger, _ int) string { return t.Action })
}

// byAction orders a version's Trigger events so a read is stable.
func byAction(q *ent.RuleVersionTriggerQuery) { q.Order(ent.Asc(ruleversiontrigger.FieldID)) }

// validateCondition checks a Rule's Condition as a Segment's is checked: it parses, every leaf
// names a Contact attribute, a Tag, an Event action or a custom field the Workspace has, and every
// Broadcast or Automation an event test's filter names is the Workspace's (messagesenders). A
// Rule's Condition may also test the triggering Event's properties, any key.
func (m *Module) validateCondition(ctx context.Context, s *ent.Scoped, cond conditiontree.Rule) error {
	size := cond.Size()
	if size > MaxConditionNodes {
		return ErrInvalid.With(fmt.Sprintf("a Condition has at most %d groups and tests, this one has %d", MaxConditionNodes, size))
	}
	_, err := m.conditions.RulePredicate(ctx, s, cond, nil)
	if errors.Is(err, condition.ErrInvalid) {
		return ErrInvalid.With(err.Error())
	}
	if err != nil {
		return err
	}
	unknown, err := m.senders.Unknown(ctx, s, condition.NamedSenders(cond.Group))
	if err != nil {
		return err
	}
	if unknown != nil {
		return ErrUnknownSender.With(unknown.Missing())
	}
	return nil
}

// storedActions validates the Actions and returns them as stored, dropping the fields that do
// not belong to each type. stored are the Rule's Actions as saved now (none for a new Rule): an
// http Action that names one of them by ID keeps the secrets it does not resend.
func (m *Module) storedActions(actions, stored []ruleaction.Action) ([]ruleaction.Action, error) {
	if len(actions) > MaxActions {
		return nil, ErrInvalid.With(fmt.Sprintf("a Rule runs at most %d Actions, this one has %d", MaxActions, len(actions)))
	}
	prev := map[string]ruleaction.Action{}
	for i := range stored {
		p := &stored[i]
		if p.Type == ruleaction.HTTP {
			prev[p.ID] = *p
		}
	}
	out := make([]ruleaction.Action, 0, len(actions))
	seen := map[string]bool{}
	for i := range actions {
		a := &actions[i]
		switch a.Type {
		case ruleaction.ApplyTag, ruleaction.RemoveTag:
			tag := strings.TrimSpace(a.Tag)
			if tag == "" {
				return nil, ErrActionTagRequired.On(actionField(i, "tag"))
			}
			out = append(out, ruleaction.Action{Type: a.Type, Tag: tag})
		case ruleaction.Enroll:
			if a.AutomationID <= 0 {
				return nil, ErrActionAutomationRequired.On(actionField(i, "automationId"))
			}
			out = append(out, ruleaction.Action{Type: a.Type, EnrollMember: a.EnrollMember})
		case ruleaction.Notify:
			// Its Members and text are checked against the Workspace (checkNotifies).
			out = append(out, ruleaction.Action{Type: a.Type, MembershipIDs: slices.Clone(a.MembershipIDs), Text: a.Text})
		case ruleaction.SetField:
			if err := checkSetFieldValue(i, a.Value); err != nil {
				return nil, err
			}
			// Its field and literal are checked against the Workspace's catalogue (checkSetFields).
			out = append(out, ruleaction.Action{Type: a.Type, SetFieldMember: a.Stored()})
		case ruleaction.RecordOptOut:
			if err := checkOptOut(i, a.OptOutMember); err != nil {
				return nil, err
			}
			// Its Automation is checked against the Workspace (requireOptOutSources).
			out = append(out, ruleaction.Action{Type: a.Type, OptOutMember: a.OptOutMember})
		case ruleaction.HTTP:
			if len(seen) >= MaxHTTPActionsPerRule {
				return nil, ErrInvalid.With(fmt.Sprintf("a Rule has at most %d http Actions", MaxHTTPActionsPerRule))
			}
			sealed, err := m.sealHTTP(*a, prev)
			if bad, ok := errors.AsType[httpcall.InvalidError](err); ok {
				return nil, refuseAction(i, bad.Field, bad.Reason)
			}
			if err != nil {
				return nil, err
			}
			if seen[sealed.ID] {
				return nil, ErrInvalid.With(fmt.Sprintf("action %d: duplicate http Action id", i+1))
			}
			seen[sealed.ID] = true
			out = append(out, sealed)
		default:
			return nil, ErrInvalid.With(fmt.Sprintf("action %d: unknown action type %q", i+1, a.Type))
		}
	}
	return out, nil
}

// checkOptOut refuses a Record opt-out of the Action at index i that no Unsubscribe can be recorded
// for (ruleaction.OptOutMember.Problem).
func checkOptOut(i int, a ruleaction.OptOutMember) error {
	if field, why := a.Problem(); field != "" {
		return refuseAction(i, field, why)
	}
	return nil
}

// requireOptOutSources refuses a Record opt-out whose Sending source is an Automation or a Topic the
// Workspace does not have, naming it (UnknownOptOutSource).
func (m *Module) requireOptOutSources(ctx context.Context, s *ent.Scoped, actions []ruleaction.Action) error {
	sources := lo.Map(actions, func(a ruleaction.Action, _ int) sendingsource.Source {
		if a.Type != ruleaction.RecordOptOut {
			return sendingsource.Source{}
		}
		return a.SendingSource
	})
	unknown, err := m.UnknownOptOutSource(ctx, s, sources)
	if err != nil || unknown == nil {
		return err
	}
	return refuseAction(unknown.Index, "sendingSource", unknown.Reason())
}

// UnknownSource is a Sending source that names an Automation or a Topic the Workspace does not have:
// the source's index among those checked and the id of the Automation or of the Topic.
type UnknownSource struct {
	Index        int
	AutomationID int64
	TopicID      int64
}

// Reason says which record the Workspace does not have.
func (u UnknownSource) Reason() string {
	if u.TopicID != 0 {
		return fmt.Sprintf("topic %d not found", u.TopicID)
	}
	return fmt.Sprintf("automation %d not found", u.AutomationID)
}

// UnknownOptOutSource finds the first of the Sending sources that is an Automation or a Topic the
// Workspace does not have, nil when there is none. One archived is still a source to leave, as the
// API's create of an Unsubscribe has it. It is the one check of a Record opt-out's source against
// the Workspace, a Rule's Action and an Automation's Step alike.
func (m *Module) UnknownOptOutSource(ctx context.Context, s *ent.Scoped, sources []sendingsource.Source) (*UnknownSource, error) {
	automationIDs := lo.FilterMap(sources, func(src sendingsource.Source, _ int) (int64, bool) { return src.AutomationID() })
	topicIDs := lo.FilterMap(sources, func(src sendingsource.Source, _ int) (int64, bool) { return src.TopicID() })
	var foundAutomations, foundTopics []int64
	var err error
	if len(automationIDs) > 0 {
		if foundAutomations, err = s.Automation().QueryWithArchived().Where(automation.IDIn(lo.Uniq(automationIDs)...)).IDs(ctx); err != nil {
			return nil, err
		}
	}
	if len(topicIDs) > 0 {
		if foundTopics, err = s.Topic().QueryWithArchived().Where(topic.IDIn(lo.Uniq(topicIDs)...)).IDs(ctx); err != nil {
			return nil, err
		}
	}
	for i, src := range sources {
		if id, isAutomation := src.AutomationID(); isAutomation && !slices.Contains(foundAutomations, id) {
			return &UnknownSource{Index: i, AutomationID: id}, nil
		}
		if id, isTopic := src.TopicID(); isTopic && !slices.Contains(foundTopics, id) {
			return &UnknownSource{Index: i, TopicID: id}, nil
		}
	}
	return nil, nil
}

// checkSetFieldValue refuses what a Set field of the Action at index i writes when a Rule cannot run
// it. A property is read from the Event the Rule fired on only: another subject (an Enrollment's
// `awaited` Event, an HTTP step's body) is no place of a Rule.
func checkSetFieldValue(i int, v ruleaction.Value) error {
	switch v.Kind {
	case ruleaction.Literal, ruleaction.Clear:
		return nil
	case ruleaction.Property:
		if !slices.Contains(conditiontree.RuleSources, v.Source) {
			return ErrInvalid.On(actionField(i, "value.subject")).With(fmt.Sprintf("action %d: a Rule copies a property of the Event it fired on only", i+1))
		}
		if strings.TrimSpace(v.Key) == "" {
			return ErrInvalid.On(actionField(i, "value.key")).With(fmt.Sprintf("action %d: a set field action needs the property's key", i+1))
		}
		return nil
	}
	return ErrInvalid.On(actionField(i, "value.kind")).With(fmt.Sprintf("action %d: unknown set field value %q", i+1, v.Kind))
}

// checkSetFields refuses a Set field the Workspace's catalogue cannot take (contacts.CheckFieldWrite,
// the one check of it), naming the Action's field.
func (m *Module) checkSetFields(ctx context.Context, s *ent.Scoped, actions []ruleaction.Action) error {
	keys := lo.FilterMap(actions, func(a ruleaction.Action, _ int) (string, bool) { return a.Field, a.Type == ruleaction.SetField })
	fields, err := m.tags.CustomFieldsByKey(ctx, s, lo.Uniq(keys))
	if err != nil {
		return err
	}
	for i := range actions {
		a := &actions[i]
		if a.Type != ruleaction.SetField {
			continue
		}
		if err := contacts.CheckFieldWrite(fields[a.Field], a.SetFieldMember); err != nil {
			// Named by the field: a literal is a different member of the contract on each surface,
			// while the Custom field the value does not fit is the same on both.
			return ErrInvalid.On(actionField(i, "field")).With(fmt.Sprintf("action %d: %s", i+1, validation.Message(err)))
		}
	}
	return nil
}

// refuseAction is ErrInvalid of field of the Action at index i for reason: under the field it says
// reason alone, and as a whole it names the Action by its place.
func refuseAction(i int, field, reason string) error {
	return ErrInvalid.Reason(actionField(i, field), reason, validation.Message(ErrInvalid.With(fmt.Sprintf("action %d: %s", i+1, reason))))
}

// actionField is the request field of the Action at index i that a refusal is about: field is the
// Action's own (`tag`, `secret`, `headers[0].name`), as every surface's write names it.
func actionField(i int, field string) string {
	return fmt.Sprintf("actions[%d].%s", i, field)
}

// sealHTTP turns an http Action being saved into its stored form. An Action that names a stored
// one by ID keeps what it does not resend; any other gets a new ID and no stored values.
func (m *Module) sealHTTP(a ruleaction.Action, prev map[string]ruleaction.Action) (ruleaction.Action, error) {
	p, known := prev[a.ID]
	out := ruleaction.Action{Type: ruleaction.HTTP, ID: a.ID}
	if !known || a.ID == "" {
		p, out.ID = ruleaction.Action{}, ulid.Make().String()
	}
	var err error
	out.Call, err = httpcall.Seal(m.cipher, a.Call, p.Call, "http action")
	return out, err
}

// OpenHTTP decrypts a stored http Action's URL, header values and secret, for its call.
func (m *Module) OpenHTTP(a ruleaction.Action) (httpcall.Opened, error) {
	return httpcall.Open(m.cipher, a.Call)
}

// Event is what Evaluate needs of a recorded Event.
type Event struct {
	// RowID identifies the stored occurrence when a property filter reads it.
	RowID     int64
	ContactID int64
	// Action is the Event's action, matched against the Rules' Trigger events.
	Action string
	// SourceID identifies the Event: the DedupKey, else the envelope's id (what persist stores
	// as the Event's source_id). A Rule fires once per SourceID.
	SourceID string
	// RecordedAt is when the Event was recorded (published to the bus, not when the client says
	// it happened); a Rule acts only on Events recorded at or after it was published.
	RecordedAt time.Time
	// Properties are the properties the Event carries.
	Properties map[string]any
}

// ActionsArgs is the job that runs a Firing's Actions. It carries no personal data: the Firing
// is read from the database, and goes with its Contact on Erasure.
type ActionsArgs struct {
	jobkind.Workspace

	FiringID int64 `json:"firing_id"`
}

// ActionsKind is the river kind of ActionsArgs.
const ActionsKind = "rule_run_actions"

func (ActionsArgs) Kind() string { return ActionsKind }

// EvaluateOccurrence reloads an Event and checks that it can still fire Rules. The
// recorded time in the original envelope decides whether a Rule was already active.
func (m *Module) EvaluateOccurrence(ctx context.Context, s *ent.Scoped, occurrence Event) error {
	row, err := s.Event().Query().Where(
		event.SourceID(occurrence.SourceID),
		event.Action(occurrence.Action),
		event.ContactID(occurrence.ContactID),
		event.LinkedOnRecording(true),
		event.RuleCaused(false),
		event.SendLocked(false),
		events.Live(), events.HumanOnly(), reactions.ReactiveOutcome(),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !PermitsOccurrence(row.Action, row.Properties) ||
		(systemevent.IsInstanceActivity(row.Action) && !strings.HasPrefix(occurrence.SourceID, events.InstanceSourceIDPrefix(s.WorkspaceID()))) {
		return nil
	}
	_, err = m.Evaluate(ctx, s, Event{
		RowID: row.ID, ContactID: occurrence.ContactID, Action: row.Action,
		SourceID: occurrence.SourceID, RecordedAt: occurrence.RecordedAt, Properties: row.Properties,
	})
	return err
}

// Evaluate matches an Event against the Workspace's active Rules (ADR 0054). For each Rule whose
// live version has the Event's action as a Trigger event, that was published before the Event and
// whose live Condition holds for the Contact right now, it writes a Firing on that live version
// and queues its Actions job in one transaction. A draft never fires (ADR 0065). The Firing is
// unique per Rule and SourceID, so an Event delivered twice fires a Rule once. A Rule whose
// Condition is false leaves nothing. Rules for one Event are independent: a failure on one is
// returned after the others have been tried.
//
// It returns the ids of the Firings it wrote. It is queue-free apart from the enqueue inside the
// transaction, so a test drives it directly.
func (m *Module) Evaluate(ctx context.Context, s *ent.Scoped, ev Event) ([]int64, error) {
	ev.Properties = events.BoundedProperties(ev.Properties)
	active, err := s.Rule().Query().
		Where(
			rule.ActivityStateEQ(rule.ActivityStateActive),
			rule.ActivatedAtLTE(ev.RecordedAt),
			rule.HasLiveVersionWith(ruleversion.HasTriggersWith(ruleversiontrigger.Action(ev.Action))),
		).
		WithLiveVersion(withTriggers).
		Order(ent.Asc(rule.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	// Every candidate's Condition is read in one statement; one that does not compile holds for
	// nobody, and the other Rules still run.
	conds := lo.Map(active, func(r *ent.Rule, _ int) conditiontree.Rule { return r.LiveVersion().Condition })
	held, err := m.conditions.RulesHold(ctx, s, condition.RulesHoldInput{ContactID: ev.ContactID, Conditions: conds, Properties: ev.Properties})
	if err != nil {
		return nil, err
	}
	var fired []int64
	var failures []error
	for i, r := range active {
		live := r.LiveVersion()
		if err := held[i].Err; err != nil {
			failures = append(failures, fmt.Errorf("rule %d: %w", r.ID, err))
			continue
		}
		if !held[i].Held {
			continue
		}
		matched, err := matchesTrigger(ctx, s, live, ev)
		if err != nil {
			failures = append(failures, fmt.Errorf("rule %d: %w", r.ID, err))
			continue
		}
		if !matched {
			continue
		}
		id, err := m.fire(ctx, s, live, ev)
		if err != nil {
			failures = append(failures, fmt.Errorf("rule %d: %w", r.ID, err))
			continue
		}
		if id != 0 {
			fired = append(fired, id)
		}
	}
	return fired, errors.Join(failures...)
}

// holds evaluates a version's Condition for the Contact against its current data, as Evaluate
// reads each candidate's (condition.Module.RulesHold): a Condition that no longer compiles (a
// custom field it named has since been deleted) holds for nobody.
func (m *Module) holds(ctx context.Context, s *ent.Scoped, cond conditiontree.Rule, ev Event) (bool, error) {
	held, err := m.conditions.RulesHold(ctx, s, condition.RulesHoldInput{ContactID: ev.ContactID, Conditions: []conditiontree.Rule{cond}, Properties: ev.Properties})
	if err != nil {
		return false, err
	}
	return held[0].Held, held[0].Err
}

// fire writes the Firing of the Rule version for the Event and queues its Actions job in the same
// transaction, and returns its id: 0 when the Rule already fired for this Event, and when, by the
// time the Firing is written, the Rule no longer fires on v for it: Evaluate read the Rule before
// this transaction, so a Delete, a Deactivate or a Publish may have landed since. It share-locks
// the Rule's row and checks it again under the lock: those moves lock the row exclusively, so each has
// either committed before the check or waits for the Firing (ADR 0098, ADR 0099).
func (m *Module) fire(ctx context.Context, s *ent.Scoped, v *ent.RuleVersion, ev Event) (int64, error) {
	var fired int64
	err := m.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		live, still, err := shareFiring(ctx, ts, v, ev)
		if err != nil || !still {
			return err
		}
		id, inserted, err := recordFiring(ctx, ts, live, ev)
		if err != nil || !inserted {
			return err
		}
		if err := q.Enqueue(ctx, ActionsArgs{WorkspaceID: ts.WorkspaceID(), FiringID: id}, nil); err != nil {
			return err
		}
		fired = id
		return nil
	})
	return fired, err
}

// firingVersion stands for a Rule share-locked to the end of the transaction while it still fires on
// its live version for an Event (shareFiring, ADR 0108): a Delete, a Deactivate or a Publish, which
// lock the row exclusively, either committed before or waits for the Firing written on it. Only
// shareFiring makes one, and recordFiring takes it.
type firingVersion struct {
	version *ent.RuleVersion
}

// shareFiring share-locks the Rule of v and checks under the lock that it still fires on v for the
// Event: active, activated before the Event was recorded, v still its live version. false when it no
// longer does.
//
// Whether v is live is read by a statement of its own, after the lock: v's publication state is a
// row of rule_versions, and a locking read that waited for a Publish re-checks only the locked
// Rule row, while a subquery in it keeps the snapshot from before the wait.
func shareFiring(ctx context.Context, s *ent.Scoped, v *ent.RuleVersion, ev Event) (firingVersion, bool, error) {
	still, err := s.Rule().Query().
		Where(
			rule.ID(v.RuleID),
			rule.ActivityStateEQ(rule.ActivityStateActive),
			rule.ActivatedAtLTE(ev.RecordedAt),
		).
		ForShare().
		IDs(ctx)
	if err != nil || len(still) == 0 {
		return firingVersion{}, false, err
	}
	live, err := s.Rule().Query().Where(rule.ID(v.RuleID), rule.HasLiveVersionWith(ruleversion.ID(v.ID))).Exist(ctx)
	if err != nil || !live {
		return firingVersion{}, false, err
	}
	return firingVersion{version: v}, true, nil
}

// recordFiring writes the Firing of the share-locked Rule's live version for the Event. The Rule
// fires once per Event: a redelivered Event, or the same Event raced, writes nothing (inserted
// false).
func recordFiring(ctx context.Context, s *ent.Scoped, live firingVersion, ev Event) (id int64, inserted bool, err error) {
	create := s.RuleFiring().Create().
		SetRuleID(live.version.RuleID).
		SetVersionID(live.version.ID).
		SetContactID(ev.ContactID).
		SetAction(ev.Action).
		SetSourceID(ev.SourceID)
	// The caller has already bounded them (events.BoundedProperties), so a Firing keeps exactly
	// what its Rule's Condition saw; none are kept absent.
	if len(ev.Properties) > 0 {
		create.SetProperties(ev.Properties)
	}
	id, err = create.
		OnConflictColumns(rulefiring.FieldWorkspaceID, rulefiring.FieldRuleID, rulefiring.FieldSourceID).
		DoNothing().
		ID(ctx)
	inserted, err = db.Inserted(err)
	return id, inserted, err
}

// Runner runs a Firing's Actions (Run) for the Rule module, with the Enroller of its Enroll
// Actions and the OptOuter of its Record opt-out Actions, which the layers above the Rules fill.
type Runner struct {
	m        *Module
	enroller Enroller
	optOuter OptOuter
}

// NewRunner builds the Runner of the module's Firings; enroller and optOuter, which are required, do
// their Enroll and Record opt-out Actions.
func NewRunner(m *Module, enroller Enroller, optOuter OptOuter) *Runner {
	return &Runner{m: m, enroller: enroller, optOuter: optOuter}
}

// Run runs a Firing's Actions in order, each independent of the others: one that fails
// is recorded as failed and the next still runs. Each result is stored as soon as it is known,
// so a retry of the job (after a database error) resumes after the last recorded Action instead
// of repeating it. An Action that outlives this job (an http call, retried for days) is recorded
// Pending and its own job queued in the same transaction; the Actions after it do not wait for
// it, and the Firing finishes when the last Pending one is recorded. A Firing that is gone (erased
// with its Contact) or finished does nothing.
func (r *Runner) Run(ctx context.Context, s *ent.Scoped, firingID int64) error {
	m := r.m
	f, err := s.RuleFiring().Get(ctx, firingID)
	if ent.IsNotFound(err) || (err == nil && f.CompletedAt != nil) {
		return nil
	}
	if err != nil {
		return err
	}
	actions, err := m.FiringActions(ctx, s, f)
	if err != nil {
		return err
	}
	results := f.Results
	// What an Action publishes (a Tag applied, an Enrollment begun) fires no Rule: Rules never
	// chain (ADR 0054).
	acting := events.CausedBy(ctx, fmt.Sprintf("rule:%d", f.RuleID))
	for len(results) < len(actions) {
		i := len(results)
		a := &actions[i]
		var res ruleaction.Result
		res, deferred, err := r.runAction(acting, s, f, i, *a)
		if err != nil {
			return err
		}
		res.Type = a.Type
		if results, err = m.record(ctx, s, f.ID, i, res, deferred, len(actions)); err != nil {
			return err
		}
	}
	return nil
}

// runAction does the index-th Action of the Firing and returns how it ended, the one place an
// Action's outcome becomes its Result: an http Action is Pending, with the job of its own it is
// handed to (HTTPArgs; deferred is nil for an Action done here); a
// tag Action changes the Contact's Tags as the `system` actor (ADR 0022), as an Automation's tag step
// does, so a Tag it creates is audited; an Enroll Action that made no Enrollment is Skipped, naming
// why (Enrollment.SkipDetail); any other outcome is actionResult's. An Action of a type nothing does
// is Failed.
func (r *Runner) runAction(ctx context.Context, s *ent.Scoped, f *ent.RuleFiring, index int, a ruleaction.Action) (res ruleaction.Result, deferred river.JobArgs, err error) {
	m := r.m
	switch a.Type {
	case ruleaction.HTTP:
		return ruleaction.Result{Status: ruleaction.Pending}, HTTPArgs{WorkspaceID: s.WorkspaceID(), FiringID: f.ID, Index: index}, nil
	case ruleaction.ApplyTag:
		_, err := m.tags.ApplyTag(ctx, m.asSystem(s), f.ContactID, a.Tag)
		res, err = actionResult(err)
		return res, nil, err
	case ruleaction.RemoveTag:
		res, err = actionResult(m.tags.RemoveTag(ctx, m.asSystem(s), f.ContactID, a.Tag))
		return res, nil, err
	case ruleaction.Notify:
		return r.notify(ctx, s, f, index, a)
	case ruleaction.SetField:
		res, err = r.setField(ctx, s, f, a)
		return res, nil, err
	case ruleaction.RecordOptOut:
		res, err = r.recordOptOut(ctx, s, f, a)
		return res, nil, err
	case ruleaction.Enroll:
		made, err := r.enroller.Enroll(ctx, s, EnrollInput{
			AutomationID: a.AutomationID, ContactID: f.ContactID, FiringID: f.ID, SourceID: f.SourceID,
		})
		if err == nil && !made.Enrolled {
			return ruleaction.Result{Status: ruleaction.Skipped, Detail: made.SkipDetail}, nil, nil
		}
		res, err = actionResult(err)
		return res, nil, err
	}
	return ruleaction.Result{Status: ruleaction.Failed, Detail: "no runner for this action type"}, nil, nil
}

// asSystem returns s acting as the `system` actor (ADR 0022), for an Action that changes an
// audited entity in the normal course of work.
func (m *Module) asSystem(s *ent.Scoped) *ent.Scoped {
	return m.bus.Act(s, events.Actor{Kind: events.ActorSystem})
}

// actionResult is an Action's outcome for the error the module that did it returned: nil
// succeeds; a refusal ends the Action, Skipped when the subject's state does not allow it now (a
// conflict, such as an Automation that is not active) and Failed otherwise, with the refusal's
// message as the detail; any other error is returned, so the Actions job retries.
func actionResult(err error) (ruleaction.Result, error) {
	if err == nil {
		return ruleaction.Result{Status: ruleaction.Succeeded}, nil
	}
	detail, ok := validation.Shown(err)
	if !ok {
		return ruleaction.Result{}, err
	}
	status := ruleaction.Failed
	if r, ok := errors.AsType[*validation.RefusalError](err); ok && r.Kind() == validation.KindConflict {
		status = ruleaction.Skipped
	}
	return ruleaction.Result{Status: status, Detail: detail}, nil
}

// record stores the Result of the index-th of a Firing's actionCount Actions and finishes the
// Firing when none is left to run or Pending. It locks the Firing row, because the Actions job and
// the job of a Pending Action write the same results. A new Result also queues the job deferred
// (nil: none) its Action was handed to, in the same transaction. A Result already recorded (a retry of the
// writer) changes nothing. It returns the Firing's results as stored.
func (m *Module) record(ctx context.Context, s *ent.Scoped, firingID int64, index int, res ruleaction.Result, deferred river.JobArgs, actionCount int) ([]ruleaction.Result, error) {
	var results []ruleaction.Result
	err := m.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		f, err := ts.RuleFiring().Query().Where(rulefiring.ID(firingID)).ForUpdate().Only(ctx)
		if err != nil {
			return err
		}
		results = f.Results
		switch {
		case index == len(results):
			results = append(results, res)
			if deferred != nil {
				if err := q.Enqueue(ctx, deferred, nil); err != nil {
					return err
				}
			}
		case index < len(results) && results[index].Status == ruleaction.Pending && res.Status != ruleaction.Pending:
			results[index] = res
		default:
			return nil
		}
		update := ts.RuleFiring().UpdateOneID(f.ID).SetResults(results)
		if len(results) == actionCount && !slices.ContainsFunc(results, func(r ruleaction.Result) bool { return r.Status == ruleaction.Pending }) {
			update.SetCompletedAt(m.now())
		}
		return update.Exec(ctx)
	})
	return results, err
}

// checkNotifies refuses a notify Action whose Members or text the Notify refuses, naming the
// Action's field; at Publish (publish true) it refuses one on an Instance with no System sender.
func (m *Module) checkNotifies(ctx context.Context, s *ent.Scoped, actions []ruleaction.Action, publish bool) error {
	for i := range actions {
		a := &actions[i]
		if a.Type != ruleaction.Notify {
			continue
		}
		err := m.notify.Check(ctx, s, a.MembershipIDs, a.Text)
		if err == nil && publish {
			err = m.notify.CheckSender()
		}
		if validation.IsRefusal(err) {
			field := "type"
			if refused, ok := errors.AsType[*validation.RefusalError](err); ok && refused.Field() != "" {
				field = refused.Field()
			}
			return ErrInvalid.On(actionField(i, field)).With(fmt.Sprintf("action %d: %s", i+1, validation.Message(err)))
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// requireAutomations rechecks each Enroll target under the Workspace lock. A Rule requires
// a kept Automation both when saving and when publishing.
func requireAutomations(ctx context.Context, l *ent.WorkspaceLocked, actions []ruleaction.Action) error {
	s := l.Scope()
	named := lo.FilterMap(actions, func(a ruleaction.Action, _ int) (int64, bool) { return a.AutomationID, a.Type == ruleaction.Enroll })
	if len(named) == 0 {
		return nil
	}
	found, err := s.Automation().QueryWithArchived().Where(automation.IDIn(lo.Uniq(named)...)).WithLiveAndDraftVersions().All(ctx)
	if err != nil {
		return err
	}
	targets := lo.SliceToMap(found, func(a *ent.Automation) (int64, *ent.Automation) { return a.ID, a })
	for i := range actions {
		a := &actions[i]
		if a.Type != ruleaction.Enroll {
			continue
		}
		target, ok := targets[a.AutomationID]
		if !ok {
			return refuseAction(i, "automationId", fmt.Sprintf("automation %d not found", a.AutomationID))
		}
		switch enrollmenttarget.Unavailable(target, 0) {
		case enrollmenttarget.Self:
			return refuseAction(i, "automationId", "an automation cannot enroll into itself")
		case enrollmenttarget.Archived:
			return refuseAction(i, "automationId", fmt.Sprintf("automation %q is archived", target.Name))
		case enrollmenttarget.SegmentEntry:
			return refuseAction(i, "automationId", fmt.Sprintf("automation %q starts on Segment entry, and a rule cannot enroll into it", target.Name))
		case enrollmenttarget.DateTrigger:
			return refuseAction(i, "automationId", fmt.Sprintf("automation %q starts on a date, and a rule cannot enroll into it", target.Name))
		}
	}
	return nil
}

// ActiveEnrollingInto returns the active Rules whose live version has an Action enrolling Contacts
// in the Automation, in id order: Live use of the Automation, which refuses its Archive (ADR 0099,
// ADR 0100). A draft enrolls nobody until it is published, and Publish refuses an archived
// Automation, so neither a draft nor an inactive Rule counts. It reads under the Workspace lock, as
// every reader of Live use does (ADR 0108).
func (m *Module) ActiveEnrollingInto(ctx context.Context, l *ent.WorkspaceLocked, automationID int64) ([]*ent.Rule, error) {
	active, err := l.Rule().Query().
		Where(rule.ActivityStateEQ(rule.ActivityStateActive), rule.HasLiveVersion()).
		WithLiveVersion(withTriggers).
		Order(ent.Asc(rule.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	var using []*ent.Rule
	for _, r := range active {
		if slices.ContainsFunc(r.LiveVersion().Actions, func(a ruleaction.Action) bool { return a.EnrollsInto(automationID) }) {
			using = append(using, r)
		}
	}
	return using, nil
}

// FiringActions returns the Actions a Firing runs: those of the Rule version that fired, which is
// never rewritten (ADR 0065), so an edit or a Publish after the Firing changes nothing it runs.
func (m *Module) FiringActions(ctx context.Context, s *ent.Scoped, f *ent.RuleFiring) ([]ruleaction.Action, error) {
	v, err := s.RuleVersion().Get(ctx, f.VersionID)
	if err != nil {
		return nil, fmt.Errorf("firing %d version: %w", f.ID, err)
	}
	return v.Actions, nil
}

// pendingHTTP is the Firing's Actions, and whether the one at index is an http Action that still
// waits for its call: a result already recorded, or an Action that is not an http one, leaves
// nothing to do.
func (m *Module) pendingHTTP(ctx context.Context, s *ent.Scoped, f *ent.RuleFiring, index int) ([]ruleaction.Action, bool, error) {
	actions, err := m.FiringActions(ctx, s, f)
	if err != nil {
		return nil, false, err
	}
	results := f.Results
	pending := index >= 0 && index < len(actions) && index < len(results) && results[index].Status == ruleaction.Pending && actions[index].Type == ruleaction.HTTP
	return actions, pending, nil
}

// notify does a notify Action: the Notify module writes its row and the Notice's event in one
// transaction, once per Firing and Action position, and the Action is Succeeded when the Notice is
// queued and Skipped, naming why, when it is not. It does not wait for the Notice, which is
// delivered off the Firing and never fails it.
func (r *Runner) notify(ctx context.Context, s *ent.Scoped, f *ent.RuleFiring, index int, a ruleaction.Action) (ruleaction.Result, river.JobArgs, error) {
	m := r.m
	rl, err := s.Rule().Query().Where(rule.ID(f.RuleID)).Only(ctx)
	if err != nil {
		return ruleaction.Result{}, nil, err
	}
	out, err := m.notify.ForRule(ctx, s, notifies.RuleNotify{
		FiringID: f.ID, ActionIndex: index, ContactID: f.ContactID, RuleName: rl.Name,
		EventAction: f.Action, EventProperties: f.Properties, MembershipIDs: a.MembershipIDs, Text: a.Text,
	})
	if err != nil {
		return ruleaction.Result{}, nil, err
	}
	if !out.Queued() {
		return ruleaction.Result{Status: ruleaction.Skipped, Detail: string(out.StepReason())}, nil, nil
	}
	return ruleaction.Result{Status: ruleaction.Succeeded}, nil, nil
}

// setField does a set_field Action as the `system` actor, as a tag Action does, in its own
// transaction under the Contact's lock (contacts.Module.WriteField, which an Automation's Set field
// step writes through too): a literal is written as saved and a property is read from the Event the
// Rule fired on. It is Skipped, naming why with the Step's reasons (FieldWriteSkip), when
// the Event lacks the property, the field's type does not read the value or the field is gone from
// the catalogue: no data arrived, nothing broke. What it records carries the Firing's cause (Run),
// so it fires no Rule.
func (r *Runner) setField(ctx context.Context, s *ent.Scoped, f *ent.RuleFiring, a ruleaction.Action) (ruleaction.Result, error) {
	m := r.m
	err := m.tags.WriteField(ctx, m.asSystem(s), f.ContactID, contacts.FieldWrite{Set: a.SetFieldMember, Source: f.Properties})
	if reason, skipped := FieldWriteSkip(err); skipped {
		return ruleaction.Result{Status: ruleaction.Skipped, Detail: string(reason)}, nil
	}
	return actionResult(err)
}

// FieldWriteSkip is the reason a field write that failed with err is skipped for, as a Step record and
// a Firing's result keep it, and false for any other error, which is a failure. A Rule's Set field and
// an Automation's Set field step both name the reasons of the contacts module's refusals here.
func FieldWriteSkip(err error) (automationstep.SkipReason, bool) {
	switch {
	case errors.Is(err, contacts.ErrNoSuchProperty):
		return automationstep.SkipNoProperty, true
	case errors.Is(err, contacts.ErrCustomFieldType):
		return automationstep.SkipTypeMismatch, true
	case errors.Is(err, contacts.ErrCustomFieldNotFound):
		return automationstep.SkipNoField, true
	}
	return "", false
}

// recordOptOut does a record_opt_out Action: the OptOuter records the opt-out of the Contact's own
// Destination on the Channel, with the Firing's cause (Run), so the Event it records fires no Rule.
// A Contact with no Destination on the Channel is Skipped with `no_destination`: no data arrived,
// nothing broke. An opt-out that already stands succeeds and changes nothing.
func (r *Runner) recordOptOut(ctx context.Context, s *ent.Scoped, f *ent.RuleFiring, a ruleaction.Action) (ruleaction.Result, error) {
	out, err := r.optOuter.OptOut(ctx, s, OptOutInput{ContactID: f.ContactID, Channel: a.Channel, Source: a.SendingSource})
	if err == nil && out.NoDestination {
		return ruleaction.Result{Status: ruleaction.Skipped, Detail: string(automationstep.SkipNoDestination)}, nil
	}
	return actionResult(err)
}
