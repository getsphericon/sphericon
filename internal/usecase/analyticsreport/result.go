package analyticsreport

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// ResultSummary is one Result of the Workspace's list over a period, over the one before it and over
// each run of its series (ADR 0404). A count is by the day of the Event, a rate by the day the
// message was sent.
type ResultSummary struct {
	Compared[ResultCounts]

	ResultID int64
	Name     string
	// Counting is workspaceresults.Figure's: set while the past is still being credited.
	Counting *float32
	// Channels is a row per Channel the Workspace has a live Integration of, sent through in either
	// period, or has a credited Event of in either, in the order channels.All lists them. Their
	// credited counts add up to the period's.
	Channels []ResultChannel
	// VisitorsDeletedUpTo is set when the period or the one before it reaches back before it: the totals miss
	// the Events of the Visitors nobody identified deleted up to then (ADR 0215).
	VisitorsDeletedUpTo *time.Time
}

// ResultCounts is the Events of a Result over some Report days: all that matched it, and those of
// them credited to a click.
type ResultCounts struct {
	From, To        string
	Total, Credited int
}

// ResultChannel is what one Channel's messages led to, in the period and in the one before it, with
// the tracked messages each rate is over.
type ResultChannel struct {
	Channel                  channels.Channel
	Tracked, PreviousTracked int
	Current, Previous        workspaceresults.Figure
}

// Result reads the Result id of the Workspace behind s over the Report days of p, with a point of
// its series per step (ADR 0377). An unknown id is workspaceresults.ErrNotFound.
func (m *UseCase) Result(ctx context.Context, s *scoped.Scoped, id int64, p reportday.Period) (*ResultSummary, error) {
	return readOver(ctx, m, s, p, func(ctx context.Context, s *scoped.Scoped, days reportday.Window) (*ResultSummary, error) {
		r, err := m.workspaceResults.Get(ctx, s, id)
		if err != nil {
			return nil, err
		}
		return m.resultSummary(ctx, s, r, compared{days: days, runs: days.Steps()})
	})
}

// askedResult is the summary of the Result id, or without one of the first of the list; nil while
// the list is empty.
func (m *UseCase) askedResult(ctx context.Context, s *scoped.Scoped, id *int64, span compared) (*ResultSummary, error) {
	if id != nil {
		r, err := m.workspaceResults.Get(ctx, s, *id)
		if err != nil {
			return nil, err
		}
		return m.resultSummary(ctx, s, r, span)
	}
	listed, err := m.workspaceResults.List(ctx, s)
	if err != nil || len(listed) == 0 {
		return nil, err
	}
	return m.resultSummary(ctx, s, listed[0], span)
}

func (m *UseCase) resultSummary(ctx context.Context, s *scoped.Scoped, r *ent.WorkspaceResult, span compared) (*ResultSummary, error) {
	both := span.days.WithPrevious()
	total, err := m.workspaceResults.Occurrences(ctx, s, r, both)
	if err != nil {
		return nil, err
	}
	credits, err := m.workspaceResults.CreditsByDay(ctx, s, r.ID, both)
	if err != nil {
		return nil, err
	}
	credited := map[string]int{}
	byChannel := map[channels.Channel]map[string]int{}
	for _, c := range credits {
		credited[c.Day] += c.Count
		if byChannel[c.Channel] == nil {
			byChannel[c.Channel] = map[string]int{}
		}
		byChannel[c.Channel][c.Day] += c.Count
	}
	out := &ResultSummary{
		ResultID: r.ID, Name: r.Name, Counting: workspaceresults.Counting(r),
		Compared: comparedOf(span, func(w reportday.Window) ResultCounts {
			return ResultCounts{
				From: w.First(), To: w.Last(),
				Total: reportday.Sum(w, total, sum), Credited: reportday.Sum(w, credited, sum),
			}
		}),
	}
	if out.VisitorsDeletedUpTo, err = m.visitorsDeletedUpTo(ctx, s, both); err != nil {
		return nil, err
	}
	out.Channels, err = m.resultChannels(ctx, s, r.ID, span.days, byChannel)
	return out, err
}

// resultChannels is the rows of a Result's Channels, from their credited Events by Report day. A
// Channel is in them as it is in the Channels table (channelRows), or with a credited Event of a
// message sent before both periods.
func (m *UseCase) resultChannels(
	ctx context.Context, s *scoped.Scoped, resultID int64, days reportday.Window, credited map[channels.Channel]map[string]int,
) ([]ResultChannel, error) {
	live, err := liveChannels(ctx, s)
	if err != nil {
		return nil, err
	}
	all := channels.All()
	sent, err := channelCounts[ChannelRow](ctx, s, all, days.WithPrevious())
	if err != nil {
		return nil, err
	}
	rated := func(w reportday.Window) (map[channels.Channel]int, error) {
		return m.workspaceResults.RatedMessages(ctx, s, workspaceresults.RatedInput{
			ResultID: resultID, SentSince: w.Since,
			Sent: outboundmessage.And(marketingOn(all...), outboundmessage.SentAtGTE(w.Since), outboundmessage.SentAtLT(w.Until)),
		})
	}
	prev := days.Previous()
	ratedNow, err := rated(days)
	if err != nil {
		return nil, err
	}
	ratedThen, err := rated(prev)
	if err != nil {
		return nil, err
	}
	sentOn := lo.GroupBy(sent, func(r ChannelRow) channels.Channel { return r.Channel })
	rows := make([]ResultChannel, 0, len(all))
	for _, ch := range all {
		split := splitByDay(days, sentOn[ch], func(r ChannelRow) string { return r.Day })
		now, then := sendsOf(split.Current), sendsOf(split.Previous)
		countNow, countThen := reportday.Sum(days, credited[ch], sum), reportday.Sum(prev, credited[ch], sum)
		if now.sent+then.sent+countNow+countThen == 0 && !lo.Contains(live, ch) {
			continue
		}
		rows = append(rows, ResultChannel{
			Channel: ch, Tracked: now.cohort.Tracked, PreviousTracked: then.cohort.Tracked,
			Current:  workspaceresults.Figure{Count: countNow, Rate: ratio.Of(ratedNow[ch], now.cohort.Tracked)},
			Previous: workspaceresults.Figure{Count: countThen, Rate: ratio.Of(ratedThen[ch], then.cohort.Tracked)},
		})
	}
	return rows, nil
}
