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
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/adsync"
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
	// nextStepAfter is how soon a platform that made a step of a replacement is read again.
	nextStepAfter = 10 * time.Minute
	// membersPage is how many Contacts of the list are read at a time.
	membersPage = 500
)

func (m *Module) stepOf(row *ent.AdAudience) adsync.Step {
	return adsync.Audience{
		Removed:    row.WantedState == adaudiencestate.WantedRemoved,
		Missing:    row.PlatformState == adaudiencestate.StateMissing,
		Named:      row.ExternalID != "",
		Unanswered: row.CallState == adaudiencestate.CallUnanswered,
		Processing: row.PlatformState == adaudiencestate.StateProcessing,
		Underway:   row.Progress != "",
		SentAt:     row.SentAt,
	}.Next(m.now())
}

// claim is one job's hold on an audience.
type claim struct {
	row       *ent.AdAudience
	step      adsync.Step
	operation string
}

// answer is what a call leaves to be recorded. The facts of the platform are recorded whatever a
// Member changed meanwhile; the state, the issue and the next call only while nothing was changed.
type answer struct {
	// externalID is the platform's id of the list, empty to clear it, nil to keep it.
	externalID *string
	// progress is what the platform has under way, empty when nothing is, nil to keep what is stored.
	progress *string
	// unmade says the call was not made.
	unmade bool
	// answered says the platform answered for the list, so it holds none the app does not know of.
	answered bool
	// leftover says the platform keeps a list of an audience it no longer has: the next calls look for it by
	// the audience's name to delete it.
	leftover bool
	// sent is the list this call sent, processed the last list the platform has processed, and
	// unlisted that it keeps none.
	sent, processed *sentList
	unlisted        bool
	state           adaudiencestate.State
	issue           adaudiencestate.Issue
	// after is when the next call is due, nil for none.
	after *time.Duration
	// deleted says the platform has no list of the audience any more.
	deleted bool
}

// sentList is one list sent to the platform.
type sentList struct {
	at     time.Time
	people int64
}

func failed(issue adaudiencestate.Issue, after time.Duration) answer {
	return answer{issue: issue, after: &after}
}

// notMade is a call that failed before it was made, so that the platform holds no more than before.
func notMade(issue adaudiencestate.Issue) answer {
	result := failed(issue, retryAfter)
	result.unmade = true
	return result
}

// Sync makes the call due for the Ad audience, if one is. A call that reached no executor is left
// due: it is returned as an error the job runner waits out (providerexecutor.Postponed) when the
// router says how long, and is otherwise left to the next sweep.
func (m *Module) Sync(ctx context.Context, s *ent.Scoped, id int64) error {
	c, err := m.claim(ctx, s, id)
	if err != nil || c == nil {
		return err
	}
	result, callErr := m.call(ctx, s, c)
	// A job whose own context ended, as when its worker stops, heard nothing of the platform.
	stopped := ctx.Err()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	switch {
	case stopped != nil && (callErr != nil || result.issue != ""):
		return errors.Join(stopped, m.letGo(ctx, s, c))
	case callErr == nil:
		return m.settle(ctx, s, c, result)
	}
	if err := m.putOff(ctx, s, c); err != nil {
		return errors.Join(callErr, err)
	}
	if _, held := providerexecutor.Postponed(callErr); !held && providerexecutor.NotHandedOver(callErr) {
		slog.WarnContext(ctx, "ad audience: the call reached no executor", "ad_audience", id, "error", callErr)
		return nil
	}
	return callErr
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
		if err := update.Exec(ctx); err != nil {
			return err
		}
		c.row = row
		if c.step == adsync.Replace && row.ExternalID == "" {
			// The claim keeps the row as it was, which a call that hands nothing over restores.
			handed := *row
			if err := moveCall(ctx, ts, &handed, triggerHandOver); err != nil {
				return err
			}
		}
		out = c
		return nil
	})
	return out, err
}

// held says whether the calls of the audience wait: its Workspace is deleted, its Connection is
// paused, discarded, refused or unusable, or, for a list to be sent, its Workspace is suspended.
func (m *Module) held(ctx context.Context, s *ent.Scoped, row *ent.AdAudience) (bool, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return false, err
	}
	if ws.DiscardedAt != nil {
		return true, nil
	}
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
	return row.WantedState != adaudiencestate.WantedRemoved && suspension.Is(ws), nil
}

// call makes the claimed call. No transaction is open while it runs.
func (m *Module) call(ctx context.Context, s *ent.Scoped, c *claim) (answer, error) {
	row := c.row
	if c.step == adsync.Forget {
		return answer{deleted: true}, nil
	}
	executor, ok := m.executor.(providerexec.AdAudienceExecutor)
	if !ok {
		return notMade(adaudiencestate.IssueUnsupported), nil
	}
	binding, err := m.connections.GetAccountBinding(ctx, s, row.ConnectionID, true)
	if err != nil {
		if _, held := providerexecutor.Postponed(err); held {
			return answer{}, err
		}
		slog.WarnContext(ctx, "ad audience: open the account", "ad_audience", row.ID, "error", err)
		return notMade(adaudiencestate.IssueConnectionUnavailable), nil
	}
	result, err := m.callAs(ctx, s, executor, c, binding)
	if err != nil || result.issue != adaudiencestate.IssueInvalidCredentials {
		return result, err
	}
	// The owner of an account with keys may have ended its token at the platform (ADR 0401). When no second
	// call answers, what the first one left there stands.
	renewed, err := m.connections.ReplaceRefused(ctx, s, binding)
	if err != nil {
		slog.WarnContext(ctx, "ad audience: replace the refused token", "ad_audience", row.ID, "error", err)
		return result, nil
	}
	if renewed == nil {
		return result, nil
	}
	second, err := m.callAs(ctx, s, executor, c, *renewed)
	if err != nil {
		slog.WarnContext(ctx, "ad audience: call again with another token", "ad_audience", row.ID, "error", err)
		return result, nil
	}
	return second, nil
}

// callAs makes the claimed call with the credentials of binding.
func (m *Module) callAs(ctx context.Context, s *ent.Scoped, executor providerexec.AdAudienceExecutor, c *claim, binding connections.AccountBinding) (answer, error) {
	switch c.step {
	case adsync.Replace, adsync.Find:
		return m.replace(ctx, s, executor, c, binding)
	case adsync.Read:
		return m.read(ctx, executor, c.row, binding)
	case adsync.Delete:
		return m.delete(ctx, executor, c.row, binding)
	case adsync.Forget:
	}
	return answer{}, fmt.Errorf("adaudiences: no call for step %d", c.step)
}

func (m *Module) replace(ctx context.Context, s *ent.Scoped, executor providerexec.AdAudienceExecutor, c *claim, binding connections.AccountBinding) (answer, error) {
	row := c.row
	finding := c.step == adsync.Find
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
	state := response.GetState()
	if finding {
		// A list that is looked for to be deleted is not deleted while an issue is answered.
		state = v1.AdAudienceState_AD_AUDIENCE_STATE_UNSPECIFIED
	}
	if result, done, err := notDone(ctx, row, state, response.GetIssue(), err, retry); done {
		if id := response.GetExternalId(); id != "" {
			result.externalID = &id
		}
		return result, err
	}
	externalID := response.GetExternalId()
	if finding {
		due := time.Duration(0)
		return answer{externalID: &externalID, answered: true, after: &due, deleted: externalID == ""}, nil
	}
	sent := &sentList{at: m.now(), people: response.GetMembersSent()}
	result := answer{
		externalID: &externalID, progress: new(response.GetProgress()), answered: true, sent: sent, state: stateOf(response.GetState()),
	}
	switch result.state {
	case adaudiencestate.StateMissing:
		empty := ""
		result.externalID, result.sent, result.unlisted = &empty, nil, true
	case adaudiencestate.StateFailed, adaudiencestate.StateProcessing:
		result.after = new(retryAfter)
	case adaudiencestate.StatePending:
		result.after = new(adsync.Every)
		result.unlisted = externalID == ""
	case adaudiencestate.StateReady, adaudiencestate.StateTooSmall:
		result.after = new(adsync.Every)
		if externalID == "" {
			result.unlisted = true
		} else {
			result.processed = sent
		}
	}
	return result.beside(response.GetIssue()), nil
}

// beside adds the issue the platform answered beside what became of the audience: a list it holds of people
// who left could not be deleted. The next call comes no sooner than the platform asks.
func (a answer) beside(issue *v1.Issue) answer {
	if issue.GetKind() == v1.IssueKind_ISSUE_KIND_UNSPECIFIED {
		return a
	}
	a.issue = issueOf(issue)
	a.leftover = a.externalID != nil && *a.externalID == ""
	switch {
	case !a.leftover:
	case a.issue == adaudiencestate.IssueUnavailable:
		a.after = new(retryAfter)
	case a.after == nil:
		a.after = new(removalRetryAfter)
	}
	if a.after != nil && issue.GetRetryAfter() != nil {
		a.after = new(max(*a.after, providerexecutor.Wait(issue.GetRetryAfter().AsDuration())))
	}
	return a
}

func (m *Module) read(ctx context.Context, executor providerexec.AdAudienceExecutor, row *ent.AdAudience, binding connections.AccountBinding) (answer, error) {
	response, err := executor.ReadAdAudience(ctx, &v1.ReadAdAudienceRequest{
		ProviderId: string(binding.ProviderID), SettingsVersion: binding.Version, AccountId: binding.AccountID,
		Credentials: binding.Credentials, Oauth: binding.OAuth, ExternalId: row.ExternalID, Name: row.Name,
		Progress: row.Progress,
	})
	if result, done, err := notDone(ctx, row, response.GetState(), response.GetIssue(), err, retryAfter); done {
		return result, err
	}
	result := answer{state: stateOf(response.GetState()), progress: new(response.GetProgress())}
	// The next list is due as it was: the reading sent none.
	rest := max(0, row.SentAt.Add(adsync.Every).Sub(m.now()))
	switch result.state {
	case adaudiencestate.StateMissing:
		empty := ""
		result.externalID, result.unlisted = &empty, true
	case adaudiencestate.StateProcessing:
		result.after = new(retryAfter)
		if *result.progress != row.Progress && response.GetIssue().GetKind() == v1.IssueKind_ISSUE_KIND_UNSPECIFIED {
			result.after = new(nextStepAfter)
		}
	case adaudiencestate.StateFailed:
		result.after = new(retryAfter)
	case adaudiencestate.StatePending:
		result.after = &rest
	case adaudiencestate.StateReady, adaudiencestate.StateTooSmall:
		result.after = &rest
		result.processed = &sentList{at: *row.SentAt, people: lo.FromPtr(row.SentPeople)}
	}
	return result.beside(response.GetIssue()), nil
}

func (m *Module) delete(ctx context.Context, executor providerexec.AdAudienceExecutor, row *ent.AdAudience, binding connections.AccountBinding) (answer, error) {
	response, err := executor.DeleteAdAudience(ctx, &v1.DeleteAdAudienceRequest{
		ProviderId: string(binding.ProviderID), SettingsVersion: binding.Version, AccountId: binding.AccountID,
		Credentials: binding.Credentials, Oauth: binding.OAuth, ExternalId: row.ExternalID, Name: row.Name,
	})
	if result, done, err := notDone(ctx, row, v1.AdAudienceState_AD_AUDIENCE_STATE_UNSPECIFIED, response.GetIssue(), err, removalRetryAfter); done {
		return result, err
	}
	return answer{deleted: true}, nil
}

// notDone is what a call that did not do what it was made for leaves. done is false for one that did, and
// for one whose answer says in state what became of the audience. A call that reached no executor is
// returned as its error. A throttle the platform answers is a failure as any other, tried again no sooner
// than the platform asks: putting it off would read and send the whole list again within a minute.
func notDone(ctx context.Context, row *ent.AdAudience, state v1.AdAudienceState, issue *v1.Issue, err error, retry time.Duration) (answer, bool, error) {
	if err == nil && (issue.GetKind() == v1.IssueKind_ISSUE_KIND_UNSPECIFIED || state != v1.AdAudienceState_AD_AUDIENCE_STATE_UNSPECIFIED) {
		return answer{}, false, nil
	}
	if providerexecutor.NotHandedOver(err) {
		return answer{}, true, err
	}
	if err != nil {
		slog.WarnContext(ctx, "ad audience: call the platform", "ad_audience", row.ID, "error", err)
	}
	return failed(issueOf(issue), max(retry, providerexecutor.Wait(issue.GetRetryAfter().AsDuration()))), true, nil
}

func issueOf(issue *v1.Issue) adaudiencestate.Issue {
	issues := map[v1.IssueKind]adaudiencestate.Issue{
		v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS: adaudiencestate.IssueInvalidCredentials,
		v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED:   adaudiencestate.IssuePermissionDenied,
		v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED:      adaudiencestate.IssueSetupRequired,
		v1.IssueKind_ISSUE_KIND_UNSUPPORTED:         adaudiencestate.IssueUnsupported,
		v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED:     adaudiencestate.IssueRequestRefused,
	}
	if out, ok := issues[issue.GetKind()]; ok {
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

// claimed runs record on the row the claim leased, under the Workspace lock. A claim another job
// took over, and a row that is gone, record nothing.
func (m *Module) claimed(ctx context.Context, s *ent.Scoped, c *claim, record func(context.Context, *ent.Scoped, *ent.AdAudience) error) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		row, err := ts.AdAudience().Query().Where(adaudience.ID(c.row.ID), adaudience.Operation(c.operation)).Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		return record(ctx, ts, row)
	})
}

func release(s *ent.Scoped, id int64) *ent.AdAudienceScopedUpdateOne {
	return s.AdAudience().UpdateOneID(id).ClearOperation().ClearLeaseEndsAt()
}

// letGo gives the audience up with nothing learnt: it stays due, and a list handed over stays
// unanswered.
func (m *Module) letGo(ctx context.Context, s *ent.Scoped, c *claim) error {
	return m.claimed(ctx, s, c, func(ctx context.Context, ts *ent.Scoped, row *ent.AdAudience) error {
		return release(ts, row.ID).Exec(ctx)
	})
}

// unhand takes back the claim's word that a list was handed over.
func unhand(ctx context.Context, s *ent.Scoped, c *claim, row *ent.AdAudience) error {
	if c.row.CallState != adaudiencestate.CallAnswered {
		return nil
	}
	return moveCall(ctx, s, row, triggerAnswer)
}

// putOff records a call that was not handed over: the audience stays due, the platform holds no more
// than before, and one overdue for long says so.
func (m *Module) putOff(ctx context.Context, s *ent.Scoped, c *claim) error {
	return m.claimed(ctx, s, c, func(ctx context.Context, ts *ent.Scoped, row *ent.AdAudience) error {
		if err := unhand(ctx, ts, c, row); err != nil {
			return err
		}
		update := release(ts, row.ID)
		if row.Revision == c.row.Revision && m.now().Sub(*c.row.NextSyncAt) >= retryAfter {
			update.SetIssue(adaudiencestate.IssueUnavailable)
		}
		return update.Exec(ctx)
	})
}

// settle records what the claimed call answered and lets the audience go.
func (m *Module) settle(ctx context.Context, s *ent.Scoped, c *claim, result answer) error {
	return m.claimed(ctx, s, c, func(ctx context.Context, ts *ent.Scoped, row *ent.AdAudience) error {
		if result.deleted && row.WantedState == adaudiencestate.WantedRemoved {
			return ts.AdAudience().DeleteOneID(row.ID).Exec(ctx)
		}
		if err := settleCall(ctx, ts, c, row, result); err != nil {
			return err
		}
		if result.deleted {
			return settleDeleted(ctx, ts, row)
		}
		update := release(ts, row.ID)
		if result.externalID != nil {
			update.SetExternalID(*result.externalID)
		}
		if result.progress != nil {
			update.SetProgress(*result.progress)
		}
		if result.sent != nil {
			update.SetSentAt(result.sent.at).SetSentPeople(result.sent.people)
		}
		if result.processed != nil {
			update.SetLastListAt(result.processed.at).SetPeopleSent(result.processed.people)
		}
		if result.unlisted {
			update.ClearLastListAt().SetPeopleSent(0)
		}
		if row.Revision != c.row.Revision {
			return update.Exec(ctx)
		}
		if result.state != "" {
			if err := movePlatform(ctx, ts, row, result.state); err != nil {
				return err
			}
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

// settleCall records whether a list may stand at the platform that the app cannot name.
func settleCall(ctx context.Context, s *ent.Scoped, c *claim, row *ent.AdAudience, result answer) error {
	switch {
	case result.leftover:
		return moveCall(ctx, s, row, triggerHandOver)
	case result.answered || result.deleted:
		return moveCall(ctx, s, row, triggerAnswer)
	case result.unmade:
		return unhand(ctx, s, c, row)
	}
	return nil
}

// settleDeleted records that nothing of an audience that is wanted stands at the platform.
func settleDeleted(ctx context.Context, s *ent.Scoped, row *ent.AdAudience) error {
	update := release(s, row.ID).SetExternalID("").SetProgress("").ClearLastListAt().SetPeopleSent(0).ClearSentAt().ClearSentPeople()
	if row.PlatformState == adaudiencestate.StateMissing {
		// The list the platform kept is gone too. It waits for a Member to turn it on again.
		return update.ClearIssue().ClearNextSyncAt().Exec(ctx)
	}
	// A Member turned it on again while the list was deleted: a new one is made.
	if err := movePlatform(ctx, s, row, adaudiencestate.StatePending); err != nil {
		return err
	}
	return update.Exec(ctx)
}
