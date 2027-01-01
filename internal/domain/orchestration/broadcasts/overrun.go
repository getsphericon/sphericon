package broadcasts

import (
	"context"
	"errors"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/warnedlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/dailylimit"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

// Overrun is the maximum per 24 hours that will not let a Broadcast out in full when it starts, the
// one a person is warned of: the Workspace's Send cap or the Provider limit of the Connection it goes
// through, and with both the one that by itself ends it later.
type Overrun struct {
	// Limit is LimitSendCap or LimitProviderLimit.
	Limit Limit
	// PerDay is what Broadcasts may use of that maximum: all of it less the Daily headroom.
	PerDay int
	// Connection is set for a LimitProviderLimit only.
	Connection *WarningConnection
	// FinishAt is when every limit it goes out under is expected to have let it out, as the estimate
	// of a sending Broadcast says it (dailylimit).
	FinishAt time.Time
	// aloneEnd is when this maximum by itself would have let it out: what two are compared by.
	aloneEnd time.Time
}

// overruns are the maximums per 24 hours that each by itself holds a Broadcast back, nil for one that
// does not.
type overruns struct {
	sendCap, providerLimit *Overrun
}

// ends is what the rule of the warned one is asked about (warnedlimit).
func (o overruns) ends() warnedlimit.Ends {
	return warnedlimit.Ends{SendCap: lo.FromPtr(o.sendCap).aloneEnd, ProviderLimit: lo.FromPtr(o.providerLimit).aloneEnd}
}

// of is the Overrun of the limit warned of, nil for none.
func (o overruns) of(limit warnedlimit.Limit) *Overrun {
	switch limit {
	case warnedlimit.SendCap:
		return o.sendCap
	case warnedlimit.ProviderLimit:
		return o.providerLimit
	case warnedlimit.None:
	}
	return nil
}

// overrunsOf adds the recipients of the Broadcast b, all of which may go from start on, to what left
// holds before it, lets all of it go from now on, each from its own moment, and says which maximums per
// 24 hours hold b back once it starts.
func (l *leftToSend) overrunsOf(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, recipients int, now, start time.Time) (overruns, error) {
	var found overruns
	// Nobody to reach waits for nothing, whatever the others still have to send.
	if recipients == 0 {
		return found, nil
	}
	if err := l.add(ctx, s, b, dailylimit.Batch{From: start, Messages: recipients}); err != nil {
		return found, err
	}
	queue, batches, err := l.queueOf(ctx, s, b)
	if err != nil {
		return found, err
	}
	finishAt := queue.PlannedEnd(now, start, batches...).At
	for _, ceiling := range queue.Ceilings {
		alone := queue.Under(ceiling.Cause).PlannedEnd(now, start, batches...)
		if alone.WaitedFor == "" {
			continue
		}
		overrun := &Overrun{Limit: limitOf(ceiling.Cause), PerDay: dailylimit.BroadcastPart(ceiling.PerDay), FinishAt: finishAt, aloneEnd: alone.At}
		switch ceiling.Cause {
		case deferralcause.SendCap:
			found.sendCap = overrun
		case deferralcause.ProviderLimit:
			account, err := l.routes.Of(ctx, s, routeOf(b))
			if err != nil {
				return found, err
			}
			overrun.Connection = &WarningConnection{ID: account.Connection, Name: account.Integration.Edges.Connection.Name}
			found.providerLimit = overrun
		case deferralcause.SlowDown, deferralcause.NotAnswering, deferralcause.SendingWindow, deferralcause.FrequencyCap: // No maximum per 24 hours is one of these.
		}
	}
	return found, nil
}

// drawnBy is the estimated audience of the scheduled Broadcast b, and whether it draws from any
// maximum of left: not when no limit holds it, nor when its plan would fail it instead, a failure of
// its own.
func (m *Module) drawnBy(ctx context.Context, s *scoped.Scoped, left *leftToSend, b *ent.Broadcast) (audience int, draws bool, err error) {
	if left.sendCap == nil {
		limited, err := left.underProviderLimit(ctx, s, b)
		if err != nil || !limited {
			return 0, false, err
		}
	}
	audience, err = m.AudienceSize(ctx, s, b)
	if errors.Is(err, ErrNoAudience) {
		return 0, false, nil
	}
	return audience, err == nil, err
}

// underProviderLimit reports whether b goes through a Connection with a maximum per 24 hours.
func (l *leftToSend) underProviderLimit(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (bool, error) {
	account, err := l.routes.Of(ctx, s, routeOf(b))
	return account.PerDay != nil, err
}
