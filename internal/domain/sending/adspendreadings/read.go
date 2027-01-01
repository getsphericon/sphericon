package adspendreadings

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adspendreading"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// reading is one try to read a page.
type reading struct {
	// row is the reading as it was when the page was asked for.
	row *ent.AdSpendReading
	// authorization is the one the call was opened under, as the Connection stores it.
	authorization string
	// startedAt, first and last are the read the page is of, checkpoint where it goes on, empty for its first page.
	startedAt   time.Time
	first, last time.Time
	checkpoint  []byte
}

// moved says that the Connection was given another ad account since the page before.
func (r *reading) moved() bool {
	return r.row.AccountID != nil && *r.row.AccountID != connections.StableAccountID(r.row.Edges.Connection)
}

// answer is what the platform answered. code is empty for a page.
type answer struct {
	account connections.AccountBinding
	page    *v1.ReadAdSpendResponse
	code    syncrun.ErrorCode
	// wait is how long the platform asked to be left alone, 0 for not at all.
	wait time.Duration
}

// Read reads the page due of the reading, if one is, and yields while the period has more. No transaction is open
// during the call. What a Member changed meanwhile, or another job read, drops the page: the next one asks again.
func (m *Module) Read(ctx context.Context, s *scoped.Scoped, readingID int64) jobrun.Outcome {
	r, err := m.begin(ctx, s, readingID)
	if err != nil || r == nil {
		return jobrun.Outcome{Err: err}
	}
	if r.moved() {
		return jobrun.Outcome{Err: m.startAnew(ctx, s, r), Yield: true}
	}
	result, err := m.call(ctx, s, r)
	if interrupted, cause := jobrun.Interrupted(ctx, err); interrupted {
		return jobrun.Outcome{Err: cause}
	}
	// A platform may limit the renewal of a token as it does the read itself.
	if throttled, ok := errors.AsType[*providerexecutor.ThrottledError](err); ok {
		result, err = answer{wait: throttled.Wait}, nil
	}
	_, held := providerexecutor.Postponed(err)
	switch {
	case held:
		return jobrun.Outcome{Err: err}
	case errors.Is(err, connections.ErrNotFound):
		return jobrun.Outcome{} // Deleted or paused since.
	case providerexecutor.NotHandedOver(err):
		slog.WarnContext(ctx, "ad spend: the read reached no executor", "reading", readingID, "error", err)
		return jobrun.Outcome{} // It stays due, for a later sweep.
	case err != nil:
		slog.WarnContext(ctx, "ad spend: the read was not answered", "reading", readingID, "error", err)
		result.code = syncrun.ServiceUnavailable
	case result.wait > 0:
		return jobrun.Outcome{Err: m.putOff(ctx, s, r, result.wait)}
	}
	if result.code != "" {
		return jobrun.Outcome{Err: m.fail(ctx, s, r, result.code)}
	}
	more, err := m.keep(ctx, s, r, result)
	if errors.Is(err, adspend.ErrPage) {
		slog.WarnContext(ctx, "ad spend: the page is wrong", "reading", readingID, "error", err)
		return jobrun.Outcome{Err: m.fail(ctx, s, r, syncrun.RecordsRejected)}
	}
	return jobrun.Outcome{Err: err, Yield: more && err == nil}
}

// begin is the page due, of the read under way or of a new one, or nil when nothing is due.
func (m *Module) begin(ctx context.Context, s *scoped.Scoped, readingID int64) (*reading, error) {
	row, err := s.AdSpendReading().Query().Where(adspendreading.ID(readingID), m.due()).WithConnection().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil //nolint:nilnil // nothing is due
	}
	if err != nil {
		return nil, err
	}
	r := &reading{row: row}
	r.authorization, err = m.connections.SealedAuthorization(ctx, s, row.ConnectionID)
	if errors.Is(err, connections.ErrNotFound) {
		return nil, nil //nolint:nilnil // deleted since
	}
	if err != nil {
		return nil, err
	}
	if row.ReadStartedAt != nil {
		r.startedAt, r.first, r.last, r.checkpoint = *row.ReadStartedAt, *row.FirstDay, *row.LastDay, row.Checkpoint
		return r, nil
	}
	definition, _, err := m.definition(ctx, row.Edges.Connection.ProviderID)
	if err != nil {
		return nil, err
	}
	// As the database keeps it, since the rows of the read are told by it.
	r.startedAt = m.now().Truncate(time.Microsecond)
	r.first, r.last = period(r.startedAt, row.ReadUntil, definition.HistoryDays)
	return r, nil
}

// request asks for the page of r as the account of as.
func (r *reading) request(as connections.AccountBinding) *v1.ReadAdSpendRequest {
	return &v1.ReadAdSpendRequest{
		Account:  as.Account,
		FirstDay: r.first.Format(time.DateOnly), LastDay: r.last.Format(time.DateOnly), Checkpoint: r.checkpoint,
	}
}

func (m *Module) call(ctx context.Context, s *scoped.Scoped, r *reading) (answer, error) {
	binding, err := m.connections.GetAccountBinding(ctx, s, r.row.ConnectionID, true)
	if err != nil {
		return unopened(ctx, err)
	}
	// unanswered is why the last call was not answered, nil when it was.
	var unanswered error
	result, err := m.connections.CallAs(ctx, s, binding, func(as connections.AccountBinding) (answer, bool, error) {
		var page *v1.ReadAdSpendResponse
		page, unanswered = m.executor.ReadAdSpend(ctx, r.request(as))
		if unanswered != nil {
			return answer{}, false, unanswered
		}
		result := answer{account: as, page: page}
		switch issue := page.GetIssue(); issue.GetKind() {
		case v1.IssueKind_ISSUE_KIND_UNSPECIFIED:
		case v1.IssueKind_ISSUE_KIND_THROTTLED:
			result.wait = providerexecutor.Wait(issue.GetRetryAfter().AsDuration())
		default:
			result.code = as.LoadFailure(issue, false)
		}
		return result, result.code == syncrun.AuthorizationRejected, nil
	})
	switch {
	case err == nil:
		return result, nil
	case unanswered != nil:
		return answer{}, unanswered
	}
	// The token was refused and no other was brought.
	return unopened(ctx, err)
}

// unopened is what a read comes to whose account was not opened, or got no other token.
func unopened(ctx context.Context, cause error) (answer, error) {
	if _, held := providerexecutor.Postponed(cause); held || ctx.Err() != nil || errors.Is(cause, connections.ErrNotFound) {
		return answer{}, cause
	}
	code := connections.FailureCode(cause)
	if code == syncrun.ServiceUnavailable {
		// Only what did not answer is logged: a refusal is told to the Workspace.
		return answer{}, cause
	}
	return answer{code: code}, nil
}

// settle records what became of the page under the Workspace lock, unless it is no longer the page due: the reading
// was turned off, another job read it, or the Connection takes no calls or was authorized anew.
func (m *Module) settle(ctx context.Context, s *scoped.Scoped, r *reading, apply func(ts *scoped.Scoped, row *ent.AdSpendReading) error) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		row, err := ts.AdSpendReading().Get(ctx, r.row.ID)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !samePage(r.row, row) {
			return nil
		}
		stands, err := m.connections.StillCalled(ctx, ts, row.ConnectionID, r.authorization)
		if err != nil || !stands {
			return err
		}
		return apply(ts, row)
	})
}

// samePage says whether the reading stands where it did: after the same page of the same read.
func samePage(a, b *ent.AdSpendReading) bool {
	same := func(x, y *time.Time) bool { return x == nil && y == nil || x != nil && y != nil && x.Equal(*y) }
	return same(a.ReadStartedAt, b.ReadStartedAt) && same(a.LastReadAt, b.LastReadAt) &&
		same(a.OverlapFoundAt, b.OverlapFoundAt) && bytes.Equal(a.Checkpoint, b.Checkpoint)
}

// keep writes the page and moves the reading past it, in one transaction, and says whether the period has more.
// A page that meets spend a person gave for the same campaigns and days, in a place no choice covers, is not kept until
// a Member chose what becomes of that.
func (m *Module) keep(ctx context.Context, s *scoped.Scoped, r *reading, got answer) (more bool, err error) {
	page, err := rowsOf(got.page)
	if err != nil {
		return false, err
	}
	of := adspend.Reading{
		ConnectionID: r.row.ConnectionID, ProviderID: got.account.ProviderID(), AccountID: got.account.AccountID,
		StartedAt: r.startedAt, FirstDay: r.first, LastDay: r.last,
	}
	err = m.settle(ctx, s, r, func(ts *scoped.Scoped, row *ent.AdSpendReading) error {
		overlap, err := m.spend.KeepPage(ctx, ts, of, adspend.KeepPageInput{Rows: page, Settled: row.OverlapChoices})
		if err != nil {
			return err
		}
		if len(overlap) > 0 {
			return forgive(ts.AdSpendReading().UpdateOneID(row.ID)).SetAccountID(of.AccountID).SetOverlap(overlap).SetOverlapFoundAt(m.now()).Exec(ctx)
		}
		more = !got.page.GetComplete()
		if !more {
			if err := m.spend.EndPeriod(ctx, ts, of); err != nil {
				return err
			}
		}
		if err := m.advance(ctx, ts, r, row, got); err != nil {
			return err
		}
		return m.connections.RecordSpendCall(ctx, ts, row.ConnectionID, connections.FeedCall{
			StartedAt: r.startedAt, Rows: int64(len(page)), More: more,
		})
	})
	return more && err == nil, err
}

// startAnew forgets how far the reading came with another ad account, and what was chosen for it: the history of the
// new one is read from its start. The rows of the old one stay as they are.
func (m *Module) startAnew(ctx context.Context, s *scoped.Scoped, r *reading) error {
	return m.settle(ctx, s, r, func(ts *scoped.Scoped, row *ent.AdSpendReading) error {
		return startOver(forgive(ts.AdSpendReading().UpdateOneID(row.ID))).ClearAccountID().ClearReadUntil().ClearLastReadAt().
			ClearOverlapChoices().SetNextReadAt(m.now()).Exec(ctx)
	})
}

// advance moves the reading past the page.
func (m *Module) advance(ctx context.Context, ts *scoped.Scoped, r *reading, row *ent.AdSpendReading, got answer) error {
	update := forgive(ts.AdSpendReading().UpdateOneID(row.ID)).SetAccountID(got.account.AccountID)
	if !got.page.GetComplete() {
		return update.SetReadStartedAt(r.startedAt).SetFirstDay(r.first).SetLastDay(r.last).SetCheckpoint(got.page.GetCheckpoint()).
			SetNextReadAt(m.now()).Exec(ctx)
	}
	now := m.now()
	return startOver(update).SetReadUntil(r.last).SetLastReadAt(now).SetNextReadAt(nextDaily(now, row.CreatedAt)).Exec(ctx)
}

// startOver forgets the read under way, so that the next page is the first of a new one.
func startOver(u *scoped.AdSpendReadingScopedUpdateOne) *scoped.AdSpendReadingScopedUpdateOne {
	return u.ClearReadStartedAt().ClearFirstDay().ClearLastDay().ClearCheckpoint()
}

// putOff leaves the platform alone for as long as it asked. It is no failure until no period was read whole for
// putOffFor, and is then told as one that began with the last.
func (m *Module) putOff(ctx context.Context, s *scoped.Scoped, r *reading, wait time.Duration) error {
	return m.settle(ctx, s, r, func(ts *scoped.Scoped, row *ent.AdSpendReading) error {
		now, whole := m.now(), row.CreatedAt
		if row.LastReadAt != nil {
			whole = *row.LastReadAt
		}
		update := ts.AdSpendReading().UpdateOneID(row.ID).SetNextReadAt(now.Add(wait))
		if now.Sub(whole) < putOffFor {
			return update.Exec(ctx)
		}
		const code = syncrun.ServiceUnavailable
		if row.FailingSince == nil {
			update.SetFailingSince(whole)
		}
		if err := update.SetErrorCode(code).Exec(ctx); err != nil {
			return err
		}
		return m.connections.RecordSpendCall(ctx, ts, row.ConnectionID, connections.FeedCall{StartedAt: r.startedAt, Failure: code})
	})
}

// fail records why the page was not read, and when it is tried again. What was read before stays. A read that the
// platform refuses to go on with begins again: the place it was at may be gone.
func (m *Module) fail(ctx context.Context, s *scoped.Scoped, r *reading, code syncrun.ErrorCode) error {
	return m.settle(ctx, s, r, func(ts *scoped.Scoped, row *ent.AdSpendReading) error {
		now, failures := m.now(), row.Failures+1
		update := ts.AdSpendReading().UpdateOneID(row.ID).SetErrorCode(code).SetFailures(failures).
			SetNextReadAt(now.Add(pause(code, failures)))
		if row.FailingSince == nil {
			update.SetFailingSince(now)
		}
		if code == syncrun.RequestRefused {
			update = startOver(update)
		}
		if err := update.Exec(ctx); err != nil {
			return err
		}
		return m.connections.RecordSpendCall(ctx, ts, row.ConnectionID, connections.FeedCall{StartedAt: r.startedAt, Failure: code})
	})
}

// rowsOf are the rows of the page in the app's words. The provider module lets no page through whose days and
// amounts cannot be read.
func rowsOf(page *v1.ReadAdSpendResponse) ([]adspend.ReadRow, error) {
	rows := make([]adspend.ReadRow, len(page.GetRows()))
	for i, row := range page.GetRows() {
		on, err := time.Parse(time.DateOnly, row.GetDay())
		if err != nil {
			return nil, fmt.Errorf("the day of a page: %w", err)
		}
		spend, err := decimal.NewFromString(row.GetSpend())
		if err != nil {
			return nil, fmt.Errorf("the spend of a page: %w", err)
		}
		rows[i] = adspend.ReadRow{
			CampaignID: row.GetCampaignId(), CampaignName: row.GetCampaignName(), Day: on,
			Currency: row.GetCurrency(), Spend: spend, Impressions: row.Impressions, Clicks: row.Clicks,
		}
	}
	return rows, nil
}
