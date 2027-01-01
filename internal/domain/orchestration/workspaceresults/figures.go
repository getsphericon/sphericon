package workspaceresults

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/resultcredit"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
)

// Figure is what a report says of one Result over a set of messages (ADR 0404).
type Figure struct {
	// Count is the Events credited to a click of one of the messages.
	Count int
	// Rate is the share of the set's tracked messages with at least one such Event, in [0,1]
	// (ADR 0191): a message with three counts once, and one with no tracked message is 0.
	Rate float32
	// Counting is the share, in [0,1], of the Result's past already credited, set while it is still
	// being credited, so the figures are partial; nil once they are whole.
	Counting *float32
}

// ResultFigure is the Figure of one Result of the list.
type ResultFigure struct {
	Figure

	ResultID int64
	Name     string
}

// BroadcastFiguresInput are the messages of a Broadcast that BroadcastFigures counts over.
type BroadcastFiguresInput struct {
	// Within narrows them to a part of the Broadcast's, such as those of one Variant of a Split test
	// (ADR 0152); empty takes every one.
	Within []predicate.OutboundMessage
	// Tracked is how many of them are tracked: a rate's denominator.
	Tracked int
}

// BroadcastFigures is the Figure of every Result of the list over the messages of the Broadcast, in
// the list's order; empty while the list is.
func (m *Module) BroadcastFigures(ctx context.Context, s *scoped.Scoped, broadcastID int64, in BroadcastFiguresInput) ([]ResultFigure, error) {
	listed, err := m.List(ctx, s)
	if err != nil || len(listed) == 0 {
		return []ResultFigure{}, err
	}
	credited := []predicate.ResultCredit{resultcredit.BroadcastID(broadcastID)}
	// A count takes the credits whatever their message's tracking, so it reads the messages only to
	// narrow to a part of them.
	if len(in.Within) > 0 {
		credited = append(credited, predicate.ResultCredit(outboundmessages.Clicked(
			resultcredit.FieldWorkspaceID, resultcredit.FieldMessageID, in.Within...)))
	}
	var counted []struct {
		ResultID int64 `json:"result_id"`
		Count    int   `json:"count"`
	}
	err = s.ResultCredit().Query().
		Where(credited...).
		GroupBy(resultcredit.FieldResultID).
		Aggregate(ent.As(ent.Count(), "count")).
		Scan(ctx, &counted)
	if err != nil {
		return nil, err
	}
	var rated []struct {
		ResultID int64 `json:"result_id"`
		Messages int   `json:"messages"`
	}
	sent := append([]predicate.OutboundMessage{outboundmessage.BroadcastID(broadcastID)}, in.Within...)
	err = s.ResultCredit().Query().
		Where(resultcredit.BroadcastID(broadcastID), inRate(sent...)).
		GroupBy(resultcredit.FieldResultID).
		Aggregate(ent.As(distinct(resultcredit.FieldMessageID), "messages")).
		Scan(ctx, &rated)
	if err != nil {
		return nil, err
	}
	counts, messages := map[int64]int{}, map[int64]int{}
	for _, row := range counted {
		counts[row.ResultID] = row.Count
	}
	for _, row := range rated {
		messages[row.ResultID] = row.Messages
	}
	return lo.Map(listed, func(r *ent.WorkspaceResult, _ int) ResultFigure {
		return resultFigure(r, counts[r.ID], ratio.Of(messages[r.ID], in.Tracked))
	}), nil
}

// inRate selects the credits a rate counts: of a message whose tracking was not withdrawn and that
// is a sent tracked message where selects, so a rate counts the very messages its denominator does
// (ADR 0191).
func inRate(where ...predicate.OutboundMessage) predicate.ResultCredit {
	return resultcredit.And(
		resultcredit.TrackingWithdrawnAtIsNil(),
		predicate.ResultCredit(outboundmessages.ClickedSentTracked(
			resultcredit.FieldWorkspaceID, resultcredit.FieldMessageID, where...)),
	)
}

// resultFigure is the figure of the Result of a row read with its run (ordered): the one place a
// report's figure is built, so each says while the Result is still being counted.
func resultFigure(r *ent.WorkspaceResult, count int, rate float32) ResultFigure {
	return ResultFigure{ResultID: r.ID, Name: r.Name, Count: count, Rate: rate, Counting: Counting(r)}
}

// LinkCount is the Events of one Result credited to a click of one link.
type LinkCount struct {
	ResultID int64
	Count    int
}

// BroadcastLinkCounts is, by the URL of each link of the Broadcast's messages that earned a credit,
// the count of each Result credited to a click of it, by the Result's id. A credit keeps the link of
// the last click, so over the links a Result's counts add up to its count of BroadcastFigures.
func (m *Module) BroadcastLinkCounts(ctx context.Context, s *scoped.Scoped, broadcastID int64) (map[string][]LinkCount, error) {
	var rows []struct {
		URL      string `json:"url"`
		ResultID int64  `json:"result_id"`
		Count    int    `json:"count"`
	}
	err := s.ResultCredit().Query().
		Where(resultcredit.BroadcastID(broadcastID), resultcredit.URLNotNil()).
		Order(ent.Asc(resultcredit.FieldResultID)).
		GroupBy(resultcredit.FieldURL, resultcredit.FieldResultID).
		Aggregate(ent.As(ent.Count(), "count")).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	counts := map[string][]LinkCount{}
	for _, row := range rows {
		counts[row.URL] = append(counts[row.URL], LinkCount{ResultID: row.ResultID, Count: row.Count})
	}
	return counts, nil
}

// distinct counts the different values of the column.
func distinct(column string) ent.AggregateFunc {
	return func(sel *sql.Selector) string {
		return sql.Count(sql.Distinct(sel.C(column)))
	}
}
