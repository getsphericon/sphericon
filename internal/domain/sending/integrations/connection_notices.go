package integrations

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/connectionpage"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ConnectionNotices reads what the Notice of a change of a Connection's sending is told against,
// when the Notice is issued (ADR 0327).
type ConnectionNotices struct {
	connections *connections.Module
	attention   *Attention
	catalog     *providercatalog.Module
}

// NewConnectionNotices builds the reads over what Needs attention shows.
func NewConnectionNotices(accounts *connections.Module, attention *Attention, catalog *providercatalog.Module) *ConnectionNotices {
	return &ConnectionNotices{connections: accounts, attention: attention, catalog: catalog}
}

// ConnectionNow is what a Notice says of a Connection that its event does not carry.
type ConnectionNow struct {
	// SendsNothing says no enabled Integration sends through the Connection.
	SendsNothing bool
	// Held says something holds every send through the Connection, asked at the end of a change.
	Held bool
	// Page is the console page the Connection is looked after on.
	Page applink.Link
}

// Tell answers the Connection of ev, a change of its sending, as it is now: nil when what ev says no
// longer holds, or is of a Connection, or an Integration, that Needs attention does not show. An end
// is answered for whoever was told of its start, whatever Needs attention shows by now. It records
// nothing: Told does, as the Notices are queued.
func (m *ConnectionNotices) Tell(ctx context.Context, s *ent.Scoped, ev events.DomainEvent) (*ConnectionNow, error) {
	switch e := ev.(type) {
	case *sendingevents.ConnectionSendingStopped:
		stands, err := m.stopStands(ctx, s, e)
		if err != nil || !stands {
			return nil, err
		}
		return m.now(ctx, s, e.Connection)
	case *sendingevents.ConnectionProbationStarted:
		standing, listed, err := m.standing(ctx, s, e.ConnectionID)
		if err != nil || !listed || standing.Enforcement != providers.EnforcementProbation || standing.Hold() != "" {
			return nil, err
		}
		return m.now(ctx, s, e.Connection)
	case *sendingevents.ConnectionSendingResumed:
		return m.end(ctx, s, e.Connection, func(standing providerlimit.Standing) bool { return standing.Hold() == "" })
	case *sendingevents.ConnectionProviderSilent:
		_, listed, err := m.standing(ctx, s, e.ConnectionID)
		if err != nil || !listed {
			return nil, err
		}
		return m.now(ctx, s, e.Connection)
	case *sendingevents.ConnectionProviderAnswered:
		return m.end(ctx, s, e.Connection, func(providerlimit.Standing) bool { return true })
	default:
		return nil, fmt.Errorf("integrations: %q is no change of a connection's sending", ev.EventName())
	}
}

// Told records, on the transaction s that queues the Notices of ev, that the Owners are told of it,
// so that its end is told to them, and says whether it still holds: false queues nothing. An event
// with no end to tell always does.
func (m *ConnectionNotices) Told(ctx context.Context, s *ent.Scoped, ev events.DomainEvent) (bool, error) {
	switch e := ev.(type) {
	case *sendingevents.ConnectionSendingStopped:
		// A refusal of one Integration ends with its save, which is not told.
		if e.IntegrationID != 0 {
			return true, nil
		}
		return m.connections.MarkStopTold(ctx, s, e.ConnectionID, holding(e.Reason))
	case *sendingevents.ConnectionProviderSilent:
		return m.connections.MarkSilenceTold(ctx, s, e.ConnectionID, e.Since)
	default:
		return true, nil
	}
}

// end answers the Connection c for the end of what its Owners were told of: nil when it is deleted
// or ended says it is not so any more. A paused Connection sends nothing.
func (m *ConnectionNotices) end(
	ctx context.Context, s *ent.Scoped, c sendingevents.Connection, ended func(providerlimit.Standing) bool,
) (*ConnectionNow, error) {
	row, err := m.connections.Kept(ctx, s, c.ConnectionID)
	if err != nil || row == nil || !ended(providerlimit.StandingOf(row)) {
		return nil, err
	}
	now, err := m.now(ctx, s, c)
	if err != nil {
		return nil, err
	}
	now.SendsNothing = now.SendsNothing || row.Paused
	now.Held = providerlimit.StandingOf(row).Hold() != ""
	return now, nil
}

// holding is the provider state that reason holds a whole Connection by.
func holding(reason holdreason.Reason) predicate.ConnectionProviderState {
	switch reason {
	case holdreason.ProviderStopped:
		return connectionproviderstate.ProviderEnforcementEQ(providers.EnforcementShutdown)
	case holdreason.ProviderRefused:
		return connectionproviderstate.ProviderRefusedAtNotNil()
	case holdreason.SettingsUnusable:
		return connectionproviderstate.SettingsStoppedAtNotNil()
	case holdreason.WorkspaceSuspended, holdreason.WorkspacePendingDeletion, holdreason.StaffHold, holdreason.NoIntegration,
		holdreason.NoConnection, holdreason.UnverifiedDomain, holdreason.TemplateUnavailable, holdreason.HighBounces,
		holdreason.ContentRefused:
		// No Connection is held for these, and no stop of one names them.
	}
	return connectionproviderstate.ConnectionID(0)
}

func (m *ConnectionNotices) stopStands(ctx context.Context, s *ent.Scoped, e *sendingevents.ConnectionSendingStopped) (bool, error) {
	if e.IntegrationID != 0 {
		refused, err := m.attention.Refused(ctx, s)
		return slices.ContainsFunc(refused, func(row *ent.Integration) bool {
			return row.ID == e.IntegrationID && sameStop(lo.FromPtr(row.Edges.ProviderState.ProviderRefusedAt), e.Since)
		}), err
	}
	standing, listed, err := m.standing(ctx, s, e.ConnectionID)
	return listed && slices.Contains(standing.Holds(), e.Reason) && sameStop(standing.Since(e.Reason), e.Since), err
}

// now reads what the event of a change of c does not carry: the page it is looked after on and
// whether anything sends through it.
func (m *ConnectionNotices) now(ctx context.Context, s *ent.Scoped, c sendingevents.Connection) (*ConnectionNow, error) {
	sends, err := m.connections.SendsThrough(ctx, s, c.ConnectionID)
	if err != nil {
		return nil, err
	}
	entries, err := m.catalog.Entries(ctx)
	if err != nil {
		return nil, err
	}
	var provider connectionpage.Provider
	if entry, listed := lo.Find(entries, func(e providercatalog.Entry) bool { return e.ProviderID == c.ProviderID }); listed {
		source := entry.DataSource
		provider = connectionpage.Provider{
			Sends:       len(entry.SendingChannels) > 0,
			Adapter:     entry.TakesWarehouseFeed() || source.GetReceiveEvents() != nil || len(source.GetSubscriptionTopics()) > 0 || len(source.GetImportStreams()) > 0,
			AdAudiences: entry.AdAudiences != nil,
		}
	}
	page := connectionpage.Of(connectionpage.Connection{
		WorkspaceID: c.WorkspaceID, ConnectionID: c.ConnectionID, ProviderID: c.ProviderID,
	}, provider)
	return &ConnectionNow{SendsNothing: !sends, Page: page}, nil
}

// sameStop reports whether the stop that stands since standing is the one an event dated since: a
// stop saved away and met again is another one, which its own event tells. The database keeps a
// moment to the microsecond.
func sameStop(standing, since time.Time) bool {
	return since.IsZero() || standing.Sub(since).Abs() < time.Microsecond
}

// standing is the standing of the Connection id, listed false when Needs attention does not show it.
func (m *ConnectionNotices) standing(ctx context.Context, s *ent.Scoped, id int64) (providerlimit.Standing, bool, error) {
	rows, err := m.connections.StandingsOf(ctx, s, id)
	if err != nil || len(rows) == 0 {
		return providerlimit.Standing{}, false, err
	}
	return providerlimit.StandingOf(rows[0]), true, nil
}
