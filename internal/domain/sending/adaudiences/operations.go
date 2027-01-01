package adaudiences

import (
	"context"
	"strconv"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Statement is a Member's word that the people of one Segment version may be passed on to the
// platform for advertising.
type Statement struct {
	SegmentVersion int64
	Stated         bool
	// UserID is the User who states it.
	UserID int64
}

// TurnOnInput is a new Ad audience of a Segment in a Connection.
type TurnOnInput struct {
	Statement

	SegmentID    int64
	ConnectionID int64
}

// TurnOn keeps a list of the Segment's latest version at the platform of the Connection. It needs
// the statement, and refuses an archived Segment. An audience being turned off, or one whose list the
// platform lost, is turned on again in its row.
func (m *Module) TurnOn(ctx context.Context, s *scoped.Scoped, in TurnOnInput) (Audience, error) {
	if !in.Stated {
		return Audience{}, ErrStatementRequired
	}
	platforms, err := m.platforms(ctx)
	if err != nil {
		return Audience{}, err
	}
	var id int64
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		seg, version, err := m.statedVersion(ctx, ts, in.SegmentID, in.SegmentVersion)
		if err != nil {
			return err
		}
		account, err := m.connections.Get(ctx, ts, in.ConnectionID)
		if err != nil {
			return err
		}
		if _, ok := platforms[account.ProviderID]; !ok {
			return errNotAdPlatform
		}
		row, err := ts.AdAudience().Query().
			Where(adaudience.ConnectionID(in.ConnectionID), adaudience.SegmentID(in.SegmentID)).Only(ctx)
		now := m.now()
		switch {
		case ent.IsNotFound(err):
			row, err = ts.AdAudience().Create().
				SetConnectionID(in.ConnectionID).SetSegmentID(in.SegmentID).SetSegmentVersionID(version).
				SetName(platformName(seg.Name)).SetWantedState(adaudiencestate.WantedOn).SetPlatformState(adaudiencestate.StatePending).
				SetPeopleSent(0).SetRevision(0).SetCallState(adaudiencestate.CallAnswered).SetNextSyncAt(now).
				SetStatedBy(in.UserID).SetStatedAt(now).
				Save(ctx)
		case err != nil:
			return err
		case row.WantedState == adaudiencestate.WantedOn && row.PlatformState != adaudiencestate.StateMissing:
			return errExists
		default:
			if row.WantedState == adaudiencestate.WantedRemoved {
				if err := moveWanted(ctx, ts, row, triggerTurnOn); err != nil {
					return err
				}
			}
			if err := movePlatform(ctx, ts, row, adaudiencestate.StatePending); err != nil {
				return err
			}
			row, err = ts.AdAudience().UpdateOneID(row.ID).
				SetSegmentVersionID(version).
				ClearIssue().SetNextSyncAt(now).AddRevision(1).SetStatedBy(in.UserID).SetStatedAt(now).
				Save(ctx)
		}
		if err != nil {
			return err
		}
		id = row.ID
		if err := m.record(ctx, ts, auditaction.AdAudienceEnable, row, in.SegmentVersion); err != nil {
			return err
		}
		return m.enqueue(ctx, ts, row.ID)
	})
	if err != nil {
		return Audience{}, err
	}
	return m.Get(ctx, s, Key{SegmentID: in.SegmentID, ID: id})
}

// statedVersion is the Segment a statement is about and the id of its version, which must be the
// latest one of a Segment that is not archived: the statement is about its people.
func (m *Module) statedVersion(ctx context.Context, s *scoped.Scoped, segmentID, number int64) (*ent.Segment, int64, error) {
	seg, err := m.segments.Get(ctx, s, segmentID)
	if err != nil {
		return nil, 0, err
	}
	if err := segments.RefuseArchived(seg); err != nil {
		return nil, 0, err
	}
	if seg.Version != number {
		return nil, 0, errVersionChanged
	}
	version, err := m.segments.Version(ctx, s, segmentID, number)
	if err != nil {
		return nil, 0, err
	}
	return seg, version.ID, nil
}

// TakeVersion moves the Ad audience to the Segment's latest version, on a new statement.
func (m *Module) TakeVersion(ctx context.Context, s *scoped.Scoped, key Key, statement Statement) (Audience, error) {
	if !statement.Stated {
		return Audience{}, ErrStatementRequired
	}
	return m.change(ctx, s, key, func(ctx context.Context, ts *scoped.Scoped, row *ent.AdAudience) (auditaction.Action, error) {
		if err := working(row); err != nil {
			return "", err
		}
		_, version, err := m.statedVersion(ctx, ts, key.SegmentID, statement.SegmentVersion)
		if err != nil {
			return "", err
		}
		if err := movePlatform(ctx, ts, row, adaudiencestate.StatePending); err != nil {
			return "", err
		}
		now := m.now()
		return auditaction.AdAudienceTakeVersion, ts.AdAudience().UpdateOneID(row.ID).
			SetSegmentVersionID(version).ClearIssue().
			SetStatedBy(statement.UserID).SetStatedAt(now).SetNextSyncAt(now).AddRevision(1).
			Exec(ctx)
	})
}

// working refuses an audience no list is sent for any more.
func working(row *ent.AdAudience) error {
	switch {
	case row.WantedState == adaudiencestate.WantedRemoved:
		return errRemoving
	case row.PlatformState == adaudiencestate.StateMissing:
		return errStopped
	}
	return nil
}

// SyncNow sends the list now, or tries the deletion of a turned-off audience now.
func (m *Module) SyncNow(ctx context.Context, s *scoped.Scoped, key Key) (Audience, error) {
	return m.change(ctx, s, key, func(ctx context.Context, ts *scoped.Scoped, row *ent.AdAudience) (auditaction.Action, error) {
		if row.WantedState == adaudiencestate.WantedOn {
			if err := working(row); err != nil {
				return "", err
			}
			if err := movePlatform(ctx, ts, row, adaudiencestate.StatePending); err != nil {
				return "", err
			}
		}
		return "", ts.AdAudience().UpdateOneID(row.ID).SetNextSyncAt(m.now()).AddRevision(1).Exec(ctx)
	})
}

// change applies one Member's change under the Workspace lock, records the action it names and
// queues the call it asks for.
func (m *Module) change(ctx context.Context, s *scoped.Scoped, key Key, apply func(context.Context, *scoped.Scoped, *ent.AdAudience) (auditaction.Action, error)) (Audience, error) {
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		row, err := readRow(ctx, ts, key)
		if err != nil {
			return err
		}
		action, err := apply(ctx, ts, row)
		if err != nil {
			return err
		}
		if action != "" {
			changed, err := readRow(ctx, ts, key)
			if err != nil {
				return err
			}
			if err := m.record(ctx, ts, action, changed, changed.Edges.SegmentVersion.Number); err != nil {
				return err
			}
		}
		return m.enqueue(ctx, ts, row.ID)
	})
	if err != nil {
		return Audience{}, err
	}
	return m.Get(ctx, s, key)
}

// TurnOff has the list deleted at the platform and then the Ad audience. One that never handed a
// list over is deleted at once: nothing stands at the platform.
func (m *Module) TurnOff(ctx context.Context, s *scoped.Scoped, key Key) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		row, err := readRow(ctx, ts, key)
		if err != nil {
			return err
		}
		if row.WantedState == adaudiencestate.WantedRemoved {
			return nil
		}
		if err := m.record(ctx, ts, auditaction.AdAudienceTurnOff, row, row.Edges.SegmentVersion.Number); err != nil {
			return err
		}
		if row.ExternalID == "" && row.CallState == adaudiencestate.CallAnswered {
			return ts.AdAudience().DeleteOneID(row.ID).Exec(ctx)
		}
		if err := moveWanted(ctx, ts, row, triggerTurnOff); err != nil {
			return err
		}
		err = ts.AdAudience().UpdateOneID(row.ID).
			ClearIssue().SetNextSyncAt(m.now()).AddRevision(1).Exec(ctx)
		if err != nil {
			return err
		}
		return m.enqueue(ctx, ts, row.ID)
	})
}

// Leave forgets the Ad audience and leaves its list at the platform.
func (m *Module) Leave(ctx context.Context, s *scoped.Scoped, key Key) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		row, err := readRow(ctx, ts, key)
		if err != nil {
			return err
		}
		if err := m.record(ctx, ts, auditaction.AdAudienceLeave, row, row.Edges.SegmentVersion.Number); err != nil {
			return err
		}
		return ts.AdAudience().DeleteOneID(row.ID).Exec(ctx)
	})
}

const (
	diffConnection     = "connection"
	diffSegment        = "segment"
	diffSegmentVersion = "segment_version"
)

func (m *Module) record(ctx context.Context, s *scoped.Scoped, action auditaction.Action, row *ent.AdAudience, version int64) error {
	diff := lo.MapValues(map[string]int64{diffConnection: row.ConnectionID, diffSegment: row.SegmentID, diffSegmentVersion: version},
		func(v int64, _ string) any { return events.Became(v) })
	return m.bus.RecordAuditIn(ctx, s, &events.AuditEntry{
		WorkspaceID: s.WorkspaceID(), Actor: s.Actor(), Action: action, TargetName: row.Name,
		TargetType: adaudience.Label, TargetID: strconv.FormatInt(row.ID, 10), Diff: diff,
	})
}
