package adaudiences

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
)

// SyncArgs is the job that makes the call due for one Ad audience: a new list, a reading of the
// platform's state, or its deletion.
type SyncArgs struct {
	jobkind.Workspace

	AdAudienceID int64 `json:"ad_audience_id"`
}

func (SyncArgs) Kind() string { return "ad_audience_sync" }

// InsertOpts gives an audience one job at a time (jobkind.QueuedOnce).
func (SyncArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce(), Queue: jobkind.QueueAdAudiences}
}

func enqueue(ctx context.Context, q events.Enqueuer, s *ent.Scoped, id int64) error {
	return q.EnqueueNow(ctx, SyncArgs{WorkspaceID: s.WorkspaceID(), AdAudienceID: id}, nil)
}

const (
	// SyncTimeout bounds one job: the call, and the reading and recording around it.
	SyncTimeout = providerexec.MaxCallDuration + 2*time.Minute
	// lease outlasts a job, so that two never overlap.
	lease = SyncTimeout + 3*time.Minute
	// recordTimeout bounds the recording of an answer the job's context no longer waits for.
	recordTimeout = 15 * time.Second
	// membersPage is how many Contacts of the list are read at a time.
	membersPage = 500
)

// step is the call a job makes.
type step int

const (
	// stepReplace sends the list.
	stepReplace step = iota
	// stepRead reads the state of a list the platform is processing.
	stepRead
	// stepDelete deletes the list at the platform.
	stepDelete
	// stepFind sends an empty list, which names a list left by a call that was never answered.
	stepFind
	// stepForget removes an audience that has no list at the platform.
	stepForget
)

func (m *Module) stepOf(row *ent.AdAudience) step {
	switch {
	case row.Wanted == adaudiencestate.WantedRemoved && row.ExternalID != "":
		return stepDelete
	case row.Wanted == adaudiencestate.WantedRemoved && row.Unanswered:
		return stepFind
	case row.Wanted == adaudiencestate.WantedRemoved:
		return stepForget
	case row.PlatformState == adaudiencestate.StateProcessing && row.LastListAt != nil && m.now().Before(row.LastListAt.Add(listEvery)):
		return stepRead
	}
	return stepReplace
}

// claim is one job's hold on an audience.
type claim struct {
	row       *ent.AdAudience
	step      step
	operation string
}

// answer is what a call leaves to be recorded. The facts of the platform are recorded whatever a
// Member changed meanwhile; the state, the issue and the next call only while nothing was changed.
type answer struct {
	// externalID is the platform's id of the list, empty to clear it, nil to keep it.
	externalID *string
	// answered says the platform answered for the list, so it holds none the app does not know of.
	answered bool
	sent     *int64
	// listedAt is when the platform took the list, and unlisted that it keeps none.
	listedAt *time.Time
	unlisted bool
	state    adaudiencestate.State
	issue    adaudiencestate.Issue
	// after is when the next call is due, nil for none.
	after *time.Duration
	// deleted says the platform has no list of the audience any more.
	deleted bool
}

func failed(issue adaudiencestate.Issue, after time.Duration) answer {
	return answer{issue: issue, after: &after}
}

// Sync makes the call due for the Ad audience, if one is. A call held back for now is returned as
// an error the job runner waits out (providerexecutor.Postponed).
func (m *Module) Sync(ctx context.Context, s *ent.Scoped, id int64) error {
	c, err := m.claim(ctx, s, id)
	if err != nil || c == nil {
		return err
	}
	result, callErr := m.call(ctx, s, c)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	if callErr != nil {
		return errors.Join(callErr, m.settle(ctx, s, c, nil))
	}
	return m.settle(ctx, s, c, &result)
}

// claim leases the audience for the call due, or answers nil: nothing is due, another job has it,
// or its Connection or Workspace holds the calls.
func (m *Module) claim(ctx context.Context, s *ent.Scoped, id int64) (*claim, error) {
	var out *claim
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		row, err := ts.AdAudience().Query().Where(adaudience.ID(id)).WithSegmentVersion().Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		now := m.now()
		if row.NextSyncAt == nil || row.NextSyncAt.After(now) || row.LeaseEndsAt != nil && row.LeaseEndsAt.After(now) {
			return nil
		}
		held, err := m.held(ctx, ts, row)
		if err != nil || held {
			return err
		}
		c := &claim{step: m.stepOf(row), operation: rand.Text()}
		update := ts.AdAudience().UpdateOneID(row.ID).SetOperation(c.operation).SetLeaseEndsAt(now.Add(lease))
		if c.step == stepReplace && row.ExternalID == "" {
			update.SetUnanswered(true)
		}
		if err := update.Exec(ctx); err != nil {
			return err
		}
		c.row = row
		out = c
		return nil
	})
	return out, err
}

// held says whether the calls of the audience wait: its Connection is paused, discarded, refused or
// unusable, or, for a list to be sent, its Workspace is suspended.
func (m *Module) held(ctx context.Context, s *ent.Scoped, row *ent.AdAudience) (bool, error) {
	account, err := s.Connection().Query().Where(connectionID(row.ConnectionID)).WithProviderState().Only(ctx)
	if ent.IsNotFound(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if holdOf(account) != "" {
		return true, nil
	}
	if row.Wanted == adaudiencestate.WantedRemoved {
		return false, nil
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return false, err
	}
	return ws.SuspendedAt != nil, nil
}

// call makes the claimed call. No transaction is open while it runs.
func (m *Module) call(ctx context.Context, s *ent.Scoped, c *claim) (answer, error) {
	row := c.row
	if c.step == stepForget {
		return answer{deleted: true}, nil
	}
	executor, ok := m.executor.(providerexec.AdAudienceExecutor)
	if !ok {
		return failed(adaudiencestate.IssueUnsupported, retryAfter), nil
	}
	binding, err := m.connections.GetAccountBinding(ctx, s, row.ConnectionID, true)
	if err != nil {
		if _, held := providerexecutor.Postponed(err); held {
			return answer{}, err
		}
		slog.WarnContext(ctx, "ad audience: open the account", "ad_audience", row.ID, "error", err)
		return failed(adaudiencestate.IssueConnectionUnavailable, retryAfter), nil
	}
	switch c.step {
	case stepReplace, stepFind:
		return m.replace(ctx, s, executor, c, binding)
	case stepRead:
		return m.read(ctx, executor, row, binding)
	case stepDelete:
		return m.delete(ctx, executor, row, binding)
	case stepForget:
	}
	return answer{}, fmt.Errorf("adaudiences: no call for step %d", c.step)
}

func (m *Module) replace(ctx context.Context, s *ent.Scoped, executor providerexec.AdAudienceExecutor, c *claim, binding connections.AccountBinding) (answer, error) {
	row := c.row
	finding := c.step == stepFind
	list := providerexec.AdAudienceList(func(func(*v1.AdAudienceMember, error) bool) {})
	if !finding {
		members, err := m.members(ctx, s, row)
		if err != nil {
			return answer{}, err
		}
		list = members
	}
	response, err := executor.ReplaceAdAudience(ctx, &v1.AdAudienceTarget{
		ProviderId: string(binding.ProviderID), SettingsVersion: binding.Version, AccountId: binding.AccountID,
		Credentials: binding.Credentials, Oauth: binding.OAuth, ExternalId: row.ExternalID, Name: row.Name,
	}, list)
	retry := retryAfter
	if finding {
		retry = removalRetryAfter
	}
	if result, done, err := notDone(ctx, row, response.GetIssue(), err, retry); done {
		if id := response.GetExternalId(); id != "" {
			result.externalID = &id
		}
		return result, err
	}
	externalID := response.GetExternalId()
	sent := response.GetMembersSent()
	if finding {
		due := time.Duration(0)
		return answer{externalID: &externalID, answered: true, after: &due, deleted: externalID == ""}, nil
	}
	result := answer{externalID: &externalID, answered: true, sent: &sent, state: stateOf(response.GetState())}
	switch result.state {
	case adaudiencestate.StateMissing:
		empty := ""
		result.externalID, result.sent, result.unlisted = &empty, nil, true
	case adaudiencestate.StateFailed:
		result.after = new(retryAfter)
	case adaudiencestate.StateProcessing:
		result.after = new(retryAfter)
		result.listedAt = new(m.now())
	case adaudiencestate.StatePending, adaudiencestate.StateReady, adaudiencestate.StateTooSmall:
		result.after = new(listEvery)
		if externalID == "" {
			result.unlisted = true
		} else {
			result.listedAt = new(m.now())
		}
	}
	return result, nil
}

func (m *Module) read(ctx context.Context, executor providerexec.AdAudienceExecutor, row *ent.AdAudience, binding connections.AccountBinding) (answer, error) {
	response, err := executor.ReadAdAudience(ctx, &v1.ReadAdAudienceRequest{
		ProviderId: string(binding.ProviderID), SettingsVersion: binding.Version, AccountId: binding.AccountID,
		Credentials: binding.Credentials, Oauth: binding.OAuth, ExternalId: row.ExternalID,
	})
	if result, done, err := notDone(ctx, row, response.GetIssue(), err, retryAfter); done {
		return result, err
	}
	result := answer{state: stateOf(response.GetState())}
	// The next list is due as it was: the reading sent none.
	rest := max(0, row.LastListAt.Add(listEvery).Sub(m.now()))
	switch result.state {
	case adaudiencestate.StateMissing:
		empty := ""
		result.externalID, result.unlisted = &empty, true
	case adaudiencestate.StateProcessing:
		result.after = new(retryAfter)
	case adaudiencestate.StateFailed:
		result.after = new(retryAfter)
	case adaudiencestate.StatePending, adaudiencestate.StateReady, adaudiencestate.StateTooSmall:
		result.after = &rest
	}
	return result, nil
}

func (m *Module) delete(ctx context.Context, executor providerexec.AdAudienceExecutor, row *ent.AdAudience, binding connections.AccountBinding) (answer, error) {
	response, err := executor.DeleteAdAudience(ctx, &v1.DeleteAdAudienceRequest{
		ProviderId: string(binding.ProviderID), SettingsVersion: binding.Version, AccountId: binding.AccountID,
		Credentials: binding.Credentials, Oauth: binding.OAuth, ExternalId: row.ExternalID,
	})
	if result, done, err := notDone(ctx, row, response.GetIssue(), err, removalRetryAfter); done {
		return result, err
	}
	return answer{deleted: true}, nil
}

// notDone is what a call that did not do what it was made for leaves: done is false for one that
// did. A call held back for now is returned as its error.
func notDone(ctx context.Context, row *ent.AdAudience, issue v1.CheckIssue, err error, retry time.Duration) (answer, bool, error) {
	if err == nil && issue == v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED {
		return answer{}, false, nil
	}
	if err == nil {
		err = providerexecutor.Throttle(issue, errRefused)
	}
	if _, held := providerexecutor.Postponed(err); held {
		return answer{}, true, err
	}
	if !errors.Is(err, errRefused) {
		slog.WarnContext(ctx, "ad audience: call the platform", "ad_audience", row.ID, "error", err)
	}
	return failed(issueOf(issue), retry), true, nil
}

var errRefused = errors.New("adaudiences: the platform refused the call")

func issueOf(issue v1.CheckIssue) adaudiencestate.Issue {
	issues := map[v1.CheckIssue]adaudiencestate.Issue{
		v1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS: adaudiencestate.IssueInvalidCredentials,
		v1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:   adaudiencestate.IssuePermissionDenied,
		v1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED:      adaudiencestate.IssueSetupRequired,
		v1.CheckIssue_CHECK_ISSUE_UNSUPPORTED:         adaudiencestate.IssueUnsupported,
	}
	if out, ok := issues[issue]; ok {
		return out
	}
	return adaudiencestate.IssueUnavailable
}

func stateOf(state v1.AdAudienceState) adaudiencestate.State {
	states := map[v1.AdAudienceState]adaudiencestate.State{
		v1.AdAudienceState_AD_AUDIENCE_STATE_PROCESSING: adaudiencestate.StateProcessing,
		v1.AdAudienceState_AD_AUDIENCE_STATE_READY:      adaudiencestate.StateReady,
		v1.AdAudienceState_AD_AUDIENCE_STATE_TOO_SMALL:  adaudiencestate.StateTooSmall,
		v1.AdAudienceState_AD_AUDIENCE_STATE_FAILED:     adaudiencestate.StateFailed,
		v1.AdAudienceState_AD_AUDIENCE_STATE_MISSING:    adaudiencestate.StateMissing,
	}
	if out, ok := states[state]; ok {
		return out
	}
	return adaudiencestate.StatePending
}

// members reads the list: the people of the pinned version who may be passed on, a page at a time
// while the call takes them.
func (m *Module) members(ctx context.Context, s *ent.Scoped, row *ent.AdAudience) (providerexec.AdAudienceList, error) {
	version := row.Edges.SegmentVersion.Number
	pages, err := m.segments.Members(ctx, s, segments.MembersInput{
		SegmentID: &row.SegmentID, Version: &version, PageSize: membersPage,
		Where: []predicate.Contact{eligibility.Advertisable()},
	})
	if err != nil {
		return nil, err
	}
	return func(yield func(*v1.AdAudienceMember, error) bool) {
		for page, err := range pages {
			if err != nil {
				yield(nil, err)
				return
			}
			for _, c := range page {
				member := &v1.AdAudienceMember{}
				if c.Email != nil {
					member.Email = string(*c.Email)
				}
				if c.Phone != nil {
					member.Phone = *c.Phone
				}
				if !yield(member, nil) {
					return
				}
			}
		}
	}, nil
}

// settle records what the claimed call answered, nil for a call that was not made, and lets the
// audience go. A claim another job took over, and a row that is gone, record nothing.
func (m *Module) settle(ctx context.Context, s *ent.Scoped, c *claim, result *answer) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		row, err := ts.AdAudience().Query().Where(adaudience.ID(c.row.ID), adaudience.Operation(c.operation)).Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		update := ts.AdAudience().UpdateOneID(row.ID).ClearOperation().ClearLeaseEndsAt()
		if result == nil {
			// Nothing was handed over, so the platform holds no more than before.
			return update.SetUnanswered(c.row.Unanswered).Exec(ctx)
		}
		if result.deleted {
			if row.Wanted == adaudiencestate.WantedRemoved {
				return ts.AdAudience().DeleteOneID(row.ID).Exec(ctx)
			}
			// A Member turned it on again while the list was deleted: a new one is made.
			return update.SetExternalID("").SetUnanswered(false).SetPlatformState(adaudiencestate.StatePending).
				ClearLastListAt().SetPeopleSent(0).Exec(ctx)
		}
		if result.externalID != nil {
			update.SetExternalID(*result.externalID)
		}
		if result.answered {
			update.SetUnanswered(false)
		}
		if result.sent != nil {
			update.SetPeopleSent(*result.sent)
		}
		if result.listedAt != nil {
			update.SetLastListAt(*result.listedAt)
		}
		if result.unlisted {
			update.ClearLastListAt()
		}
		if row.Revision != c.row.Revision {
			return update.Exec(ctx)
		}
		if result.state != "" {
			update.SetPlatformState(result.state)
		}
		if result.issue == "" {
			update.ClearIssue()
		} else {
			update.SetIssue(result.issue)
		}
		if result.after == nil {
			update.ClearNextSyncAt()
		} else {
			update.SetNextSyncAt(m.now().Add(*result.after))
		}
		return update.Exec(ctx)
	})
}
