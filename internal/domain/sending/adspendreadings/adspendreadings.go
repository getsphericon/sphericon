// Package adspendreadings reads the ad spend of a Connection (ADR 0427, GLOSSARY "Ad spend"): a Member turns the
// reading on, the history the platform tells is read once, and the last 30 days are read anew each day, since a
// platform corrects its figures. The rows are the ad spend module's; this one owns when a period is read, how far
// a read came, what is wrong with it, and what a Member chose about spend given before.
package adspendreadings

import (
	"context"
	"slices"
	"strconv"
	"time"

	providerexec "github.com/getsphericon/integrations"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adspendreading"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendoverlap"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// Refusals of what a Member asks.
var (
	errTurnedOn       = validation.Conflict("adspendreadings: the reading is turned on", i18n.ErrorsAdSpendReadingTurnedOn)
	errTurnedOff      = validation.Conflict("adspendreadings: the reading is not turned on", i18n.ErrorsAdSpendReadingTurnedOff)
	errNotOffered     = validation.Conflict("adspendreadings: the provider tells no ad spend", i18n.ErrorsAdSpendReadingNotOffered)
	errNoOverlap      = validation.Conflict("adspendreadings: nothing waits for a choice", i18n.ErrorsAdSpendReadingNoOverlap)
	errOverlapMoved   = validation.Conflict("adspendreadings: other places wait than the choice is for", i18n.ErrorsAdSpendReadingOverlapMoved)
	errOverlapWaits   = validation.Conflict("adspendreadings: a choice comes first", i18n.ErrorsAdSpendReadingOverlapWaits)
	errConnectionHeld = validation.Conflict("adspendreadings: the Connection takes no calls", i18n.ErrorsAdSpendReadingConnectionHeld)
)

var _ = db.Declare(
	db.Fault("ad_spend_readings_connection_id_key", "a reading is looked for and made under the Workspace lock"),
)

// Module is the readings of ad spend of the Workspaces.
type Module struct {
	bus         *events.Bus
	now         func() time.Time
	connections *connections.Module
	catalog     *providercatalog.Module
	spend       *adspend.Module
	executor    providerexec.AdSpendReader
}

// Deps are the services the Module is built over.
type Deps struct {
	Bus         *events.Bus
	Now         func() time.Time
	Connections *connections.Module
	Catalog     *providercatalog.Module
	Spend       *adspend.Module
	Executor    providerexec.AdSpendReader
}

// New builds the module.
func New(deps Deps) *Module {
	return &Module{
		bus: deps.Bus, now: deps.Now, connections: deps.Connections, catalog: deps.Catalog, spend: deps.Spend,
		executor: deps.Executor,
	}
}

// State is where the reading of a Connection stands.
//
// It is a closed enum (rule 19 of REVIEW.md).
type State string

const (
	// StateHistory: the history is being read for the first time.
	StateHistory State = "history"
	// StateFollowing: the history is in, and the last days are read anew each day.
	StateFollowing State = "following"
	// StateOverlap: the read waits for a Member's choice about spend that a person gave.
	StateOverlap State = "overlap"
	// StatePaused: the Connection takes no calls, so nothing is read.
	StatePaused State = "paused"
)

// Reading is the reading of ad spend of a Connection as it reads. The rest is empty while it is off.
type Reading struct {
	TurnedOn bool
	State    State
	// LastReadAt is when a period was last read whole, nil before the first.
	LastReadAt *time.Time
	// NextReadAt is when the next page or try is due, nil while the reading waits or is paused.
	NextReadAt *time.Time
	// ErrorCode is why the last try failed, nil once one succeeds.
	ErrorCode *syncrun.ErrorCode
	// Overlap are the first places without a choice that hold spend a person gave, while the reading waits for one.
	Overlap []adspend.Elsewhere
}

// Get is the reading of the Connection, or connections.ErrNotFound.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped, connectionID int64) (Reading, error) {
	if _, err := m.connections.Get(ctx, s, connectionID); err != nil {
		return Reading{}, err
	}
	row, err := s.AdSpendReading().Query().Where(adspendreading.ConnectionID(connectionID)).Only(ctx)
	if ent.IsNotFound(err) {
		return Reading{}, nil
	}
	if err != nil {
		return Reading{}, err
	}
	called, err := s.AdSpendReading().Query().Where(adspendreading.ID(row.ID), readable()).Exist(ctx)
	if err != nil {
		return Reading{}, err
	}
	reading := Reading{
		TurnedOn: true, State: StateFollowing, LastReadAt: row.LastReadAt, NextReadAt: &row.NextReadAt,
		ErrorCode: row.ErrorCode, Overlap: row.Overlap,
	}
	switch {
	case !called:
		reading.State, reading.NextReadAt = StatePaused, nil
	case row.OverlapFoundAt != nil:
		reading.State, reading.NextReadAt = StateOverlap, nil
	case row.ReadUntil == nil:
		reading.State = StateHistory
	}
	return reading, nil
}

// TurnOn starts the reading of the Connection's ad spend with the whole history. Turned on again after it was
// turned off, it reads the history again, over the rows it brought before.
func (m *Module) TurnOn(ctx context.Context, s *scoped.Scoped, connectionID int64) (Reading, error) {
	account, err := m.connections.Get(ctx, s, connectionID)
	if err != nil {
		return Reading{}, err
	}
	_, offered, err := m.definition(ctx, account.ProviderID)
	if err != nil {
		return Reading{}, err
	}
	if !offered {
		return Reading{}, errNotOffered
	}
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		account, err := m.connections.Get(ctx, ts, connectionID)
		if err != nil {
			return err
		}
		on, err := ts.AdSpendReading().Query().Where(adspendreading.ConnectionID(connectionID)).Exist(ctx)
		if err != nil {
			return err
		}
		if on {
			return errTurnedOn
		}
		// The time of day it is turned on at is the reading's own (nextDaily).
		now := m.now()
		row, err := ts.AdSpendReading().Create().SetConnectionID(connectionID).
			SetCreatedAt(now).SetNextReadAt(now).Save(ctx)
		if err != nil {
			return err
		}
		if err := m.record(ctx, ts, account, row, auditaction.AdSpendReadingEnable, nil); err != nil {
			return err
		}
		return m.enqueue(ctx, ts, row.ID)
	})
	if err != nil {
		return Reading{}, err
	}
	return m.Get(ctx, s, connectionID)
}

// definition is what the Provider says of the ad spend it tells, and whether it tells any.
func (m *Module) definition(ctx context.Context, id providers.ID) (providercatalog.AdSpend, bool, error) {
	entries, err := m.catalog.Entries(ctx)
	if err != nil {
		return providercatalog.AdSpend{}, false, err
	}
	entry, ok := lo.Find(entries, func(e providercatalog.Entry) bool { return e.ProviderID == id && e.TellsAdSpend() })
	if !ok {
		return providercatalog.AdSpend{}, false, nil
	}
	return *entry.AdSpend, true, nil
}

// TurnOff ends the reading. The spend it brought stays, as it was last read.
func (m *Module) TurnOff(ctx context.Context, s *scoped.Scoped, connectionID int64) (Reading, error) {
	return m.change(ctx, s, connectionID, func(ts *scoped.Scoped, account *ent.Connection, row *ent.AdSpendReading) error {
		if err := m.connections.StopSpendRun(ctx, ts, connectionID); err != nil {
			return err
		}
		if err := ts.AdSpendReading().DeleteOneID(row.ID).Exec(ctx); err != nil {
			return err
		}
		return m.record(ctx, ts, account, row, auditaction.AdSpendReadingTurnOff, nil)
	})
}

const diffChoice = "overlap_choice"

// SettleOverlapInput is a choice, and the places the Member was shown when they made it.
type SettleOverlapInput struct {
	Places []adspendoverlap.Place
	Choice adspendoverlap.Choice
}

// SettleOverlap goes on with a read that waits, and says what becomes of spend that a person gives for the same
// campaigns and days: it is replaced, or kept and added up. The choice holds for the places it names, and for every read
// from then on. They must be those the reading waits for (Reading.Overlap): another Member may have settled the ones
// that were shown, and the read met others since.
func (m *Module) SettleOverlap(ctx context.Context, s *scoped.Scoped, connectionID int64, in SettleOverlapInput) (Reading, error) {
	return m.change(ctx, s, connectionID, func(ts *scoped.Scoped, account *ent.Connection, row *ent.AdSpendReading) error {
		if row.OverlapFoundAt == nil {
			return errNoOverlap
		}
		waits := lo.Map(row.Overlap, func(e adspend.Elsewhere, _ int) adspendoverlap.Place { return e.Place() })
		if !lo.ElementsMatch(in.Places, waits) {
			return errOverlapMoved
		}
		settled := slices.Concat(row.OverlapChoices, lo.Map(waits, func(p adspendoverlap.Place, _ int) adspendoverlap.Settled {
			return adspendoverlap.Settled{Origin: p.Origin, AccountID: p.AccountID, Choice: in.Choice}
		}))
		err := ts.AdSpendReading().UpdateOneID(row.ID).SetOverlapChoices(settled).ClearOverlap().ClearOverlapFoundAt().
			SetNextReadAt(m.now()).Exec(ctx)
		if err != nil {
			return err
		}
		diff := map[string]any{diffChoice: events.Became(string(in.Choice))}
		if err := m.record(ctx, ts, account, row, auditaction.AdSpendReadingSettleOverlap, diff); err != nil {
			return err
		}
		return m.enqueue(ctx, ts, row.ID)
	})
}

// ReadNow makes the next page due at once: a Member mended what failed, or wants the figures of now.
func (m *Module) ReadNow(ctx context.Context, s *scoped.Scoped, connectionID int64) (Reading, error) {
	return m.change(ctx, s, connectionID, func(ts *scoped.Scoped, _ *ent.Connection, row *ent.AdSpendReading) error {
		called, err := ts.AdSpendReading().Query().Where(adspendreading.ID(row.ID), readable()).Exist(ctx)
		if err != nil {
			return err
		}
		switch {
		case !called:
			return errConnectionHeld
		case row.OverlapFoundAt != nil:
			return errOverlapWaits
		}
		if err := ts.AdSpendReading().UpdateOneID(row.ID).SetNextReadAt(m.now()).Exec(ctx); err != nil {
			return err
		}
		return m.enqueue(ctx, ts, row.ID)
	})
}

// GoOn makes a failing reading of the Connection due now, and forgets how often it failed: the Connection was
// authorized again.
func (m *Module) GoOn(ctx context.Context, s *scoped.Scoped, connectionID int64) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		row, err := ts.AdSpendReading().Query().
			Where(adspendreading.ConnectionID(connectionID), adspendreading.FailingSinceNotNil()).Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		err = forgive(ts.AdSpendReading().UpdateOneID(row.ID)).SetNextReadAt(m.now()).Exec(ctx)
		if err != nil {
			return err
		}
		return m.enqueue(ctx, ts, row.ID)
	})
}

// forgive forgets the failures in a row.
func forgive(u *scoped.AdSpendReadingScopedUpdateOne) *scoped.AdSpendReadingScopedUpdateOne {
	return u.ClearErrorCode().SetFailures(0).ClearFailingSince()
}

// change applies what a Member asks of the reading of the Connection under the Workspace lock, as the recording of a
// page does (read.go), so a read under way finds what was changed. A Connection whose reading is off is refused.
func (m *Module) change(ctx context.Context, s *scoped.Scoped, connectionID int64,
	apply func(ts *scoped.Scoped, account *ent.Connection, row *ent.AdSpendReading) error,
) (Reading, error) {
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		account, err := m.connections.Get(ctx, ts, connectionID)
		if err != nil {
			return err
		}
		row, err := ts.AdSpendReading().Query().Where(adspendreading.ConnectionID(connectionID)).Only(ctx)
		if ent.IsNotFound(err) {
			return errTurnedOff
		}
		if err != nil {
			return err
		}
		return apply(ts, account, row)
	})
	if err != nil {
		return Reading{}, err
	}
	return m.Get(ctx, s, connectionID)
}

func (m *Module) record(ctx context.Context, s *scoped.Scoped, account *ent.Connection, row *ent.AdSpendReading, action auditaction.Action, diff map[string]any) error {
	return m.bus.RecordAuditIn(ctx, s, &events.AuditEntry{
		WorkspaceID: s.WorkspaceID(), Actor: s.Actor(), Action: action, TargetName: account.Name,
		TargetType: adspendreading.Label, TargetID: strconv.FormatInt(row.ID, 10), Diff: diff,
	})
}

// ListRuns reads a page of the reads of the Connection's ad spend, newest first.
func (m *Module) ListRuns(ctx context.Context, s *scoped.Scoped, connectionID int64, p pagination.Params) (pagination.Page[connections.SyncRun], error) {
	waits, err := s.AdSpendReading().Query().
		Where(adspendreading.ConnectionID(connectionID), adspendreading.OverlapFoundAtNotNil()).Exist(ctx)
	if err != nil {
		return pagination.Page[connections.SyncRun]{}, err
	}
	return m.connections.ListSpendRuns(ctx, s, connectionID, connections.ListSpendRunsInput{Waits: waits, Page: p})
}

// noticeAfter is how long a reading fails before the Workspace is told, of a failure that may pass by itself.
const noticeAfter = 3 * time.Hour

// putOffFor is how long a platform that only asks to wait lets no period be read whole before that counts as a
// failure. A feed is told of once its failures outlast its usual interval (feedretry.NoticeAfter). A period of ad
// spend is read once a day, and a limit counted by the day puts one off to the next, so this is three of them.
const putOffFor = 3 * day

// Troubled is a reading a Member has to act on.
type Troubled struct {
	ConnectionID int64
	// Name is the Connection's.
	Name string
	// Waits says that the reading waits for a choice about spend a person gave. Otherwise it fails.
	Waits bool
	Since time.Time
}

// ListTroubled lists the readings the Workspace has to be told of: one that waits for a choice, one that fails
// for a reason only a person mends, and one that has failed for noticeAfter, as one that is only put off does after
// putOffFor. One whose Connection takes no calls is
// not among them, as in warehousefeeds.Module.ListFailing.
func (m *Module) ListTroubled(ctx context.Context, s *scoped.Scoped) ([]Troubled, error) {
	rows, err := s.AdSpendReading().Query().
		Where(readable(), adspendreading.Or(adspendreading.OverlapFoundAtNotNil(), adspendreading.FailingSinceNotNil())).
		WithConnection().Order(ent.Asc(adspendreading.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.FilterMap(rows, func(row *ent.AdSpendReading, _ int) (Troubled, bool) {
		out := Troubled{ConnectionID: row.ConnectionID, Name: row.Edges.Connection.Name}
		if row.OverlapFoundAt != nil {
			out.Waits, out.Since = true, *row.OverlapFoundAt
			return out, true
		}
		out.Since = *row.FailingSince
		return out, needsPerson(lo.FromPtr(row.ErrorCode)) || !out.Since.After(m.now().Add(-noticeAfter))
	}), nil
}

// LastReads is when the ad spend of each Connection with a reading was last read whole, nil for one that never was.
func (m *Module) LastReads(ctx context.Context, s *scoped.Scoped) (map[int64]*time.Time, error) {
	rows, err := s.AdSpendReading().Query().All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(rows, func(row *ent.AdSpendReading) (int64, *time.Time) { return row.ConnectionID, row.LastReadAt }), nil
}
