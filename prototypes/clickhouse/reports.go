package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
)

// figures are the numbers of a report by name, so that two databases' reports compare.
type figures map[string]string

func (f figures) add(name string, v any) { f[name] = fmt.Sprint(v) }

func (f figures) diff(o figures) []string {
	var out []string
	for _, k := range slices.Sorted(maps.Keys(f)) {
		if f[k] != o[k] {
			out = append(out, fmt.Sprintf("%s: %s and %s", k, f[k], o[k]))
		}
	}
	for k := range o {
		if _, ok := f[k]; !ok {
			out = append(out, k+" is missing")
		}
	}
	return out
}

type report struct {
	name     string
	days     int
	postgres func(context.Context, *instance, int) (figures, error)
	store    func(context.Context, *store, reportday.Window) (figures, error)
}

var reports = []report{
	{"email.30d", 30, emailOnPostgres, emailOnStore}, {"email.365d", 365, emailOnPostgres, emailOnStore},
	{"revenue.30d", 30, revenueOnPostgres, revenueOnStore}, {"revenue.365d", 365, revenueOnPostgres, revenueOnStore},
}

// measureReports measures the app's own email and revenue reports, or the same figures from ClickHouse, which
// it compares with the app's.
func measureReports(ctx context.Context, s *store) error {
	in, err := newInstance(nil)
	if err != nil {
		return err
	}
	defer in.close()
	zone := "America/New_York"
	for _, rep := range reports {
		if !chosen(rep.name) {
			continue
		}
		window, err := reportday.Last(rep.days).WindowIn(now(), &zone)
		if err != nil {
			return err
		}
		waitQuiet()
		r := result{Kind: "report", Label: *label, Case: rep.name}
		var took []time.Duration
		var got figures
		n := *runs + 1
		if *cold {
			n = 1
		}
		for i := range n {
			start := time.Now()
			if s == nil {
				got, err = rep.postgres(ctx, in, rep.days)
			} else {
				s.queries = nil
				got, err = rep.store(ctx, s, window)
			}
			if err != nil {
				r.Error = err.Error()
				break
			}
			if i > 0 || *cold {
				took = append(took, time.Since(start))
			}
		}
		r.Total = summarize(took)
		if s != nil && r.Error == "" {
			r.Events, r.Read = s.events, s.read
			if err := s.cost(ctx, &r); err != nil {
				return err
			}
			if !*cold {
				want, err := rep.postgres(ctx, in, rep.days)
				if err != nil {
					return err
				}
				if d := want.diff(got); len(d) > 0 {
					r.Error = fmt.Sprintf("%d of %d figures differ: %s", len(d), len(want), strings.Join(d[:min(3, len(d))], "; "))
				} else {
					fmt.Printf("%d figures equal\n", len(want))
				}
			}
		}
		show(r)
	}
	return nil
}

func emailOnPostgres(ctx context.Context, in *instance, days int) (figures, error) {
	rep, err := in.reports.Email(ctx, in.scope, reportday.Last(days))
	if err != nil {
		return nil, err
	}
	f := figures{}
	for name, p := range map[string]analyticsreport.EmailPeriod{"current": rep.Current, "previous": rep.Previous} {
		f.add(name+".sent", p.Sent)
		f.add(name+".unconfirmed", p.Unconfirmed)
		f.add(name+".broadcast", p.Surfaces.Broadcast)
		f.add(name+".automation", p.Surfaces.Automation)
		f.add(name+".transactional", p.Surfaces.Transactional)
		f.add(name+".tracked", p.Cohort.Tracked)
		f.add(name+".clicked", p.Cohort.Clicked)
		f.add(name+".untracked", p.Cohort.Untracked)
		f.add(name+".opened", p.Opened)
		f.add(name+".machine", p.MachineOpened)
		f.add(name+".bounced", p.Bounced)
		f.add(name+".complained", p.Complained)
	}
	for _, p := range rep.Series {
		f.add(p.From+".sent", p.Sent)
		f.add(p.From+".opened", p.Opened)
		f.add(p.From+".clicked", p.Clicked)
	}
	return f, nil
}

func (s *store) context(ctx context.Context) context.Context {
	queryNumber++
	id := fmt.Sprintf("proto-%d-%d", time.Now().UnixNano(), queryNumber)
	s.queries = append(s.queries, id)
	return clickhouse.Context(ctx, clickhouse.WithSettings(s.settings), clickhouse.WithQueryID(id))
}

const isSet = " > toDateTime64(0, 6, 'UTC')"

type emailDay struct {
	Day                                                    string
	Kind                                                   string
	Sent, Unconfirmed, Tracked, Clicked, Untracked, Opened uint64
}

func (a emailDay) plus(b emailDay) emailDay {
	return emailDay{Sent: a.Sent + b.Sent, Unconfirmed: a.Unconfirmed + b.Unconfirmed, Tracked: a.Tracked + b.Tracked, Clicked: a.Clicked + b.Clicked, Untracked: a.Untracked + b.Untracked, Opened: a.Opened + b.Opened}
}

func emailOnStore(ctx context.Context, s *store, w reportday.Window) (figures, error) {
	both, zone := w.WithPrevious(), w.Loc.String()
	sent := " WHERE workspace_id = 1 AND channel = 'email' AND sent_at >= fromUnixTimestamp64Micro(?) AND sent_at < fromUnixTimestamp64Micro(?)"
	// A message is claimed before it is sent, which bounds the other order's key from above.
	sent += " AND claimed_at < fromUnixTimestamp64Micro(?)"
	span := []any{both.Since.UnixMicro(), both.Until.UnixMicro(), both.Until.UnixMicro()}
	day := "toString(toDate(sent_at, ?)) AS Day"
	args := func(more ...any) []any { return append(append([]any{zone}, span...), more...) }
	type stamps struct {
		Day                 string
		Bounced, Complained uint64
	}
	var hygiene []stamps
	if err := s.ch.Select(s.context(ctx), &hygiene, "SELECT "+day+", countIf(bounced_at"+isSet+") AS Bounced, countIf(complained_at"+isSet+") AS Complained FROM "+s.f(s.messages)+sent+
		" AND delivery_state = 'sent' GROUP BY Day", args()...); err != nil {
		return nil, err
	}
	type count struct {
		Day   string
		Count uint64
	}
	var machine []count
	if err := s.ch.Select(s.context(ctx), &machine, "SELECT "+day+", count() AS Count FROM "+s.f(s.messages)+sent+
		" AND delivery_state = 'sent' AND kind IN ('broadcast', 'automation') AND tracked AND NOT (tracking_withdrawn_at"+isSet+") AND id IN (SELECT JSONExtractInt(properties, 'outboundMessageId') FROM "+
		s.f(s.events)+" WHERE workspace_id = 1 AND action = 'email.opened' AND machine) GROUP BY Day", args()...); err != nil {
		return nil, err
	}
	var rows []emailDay
	if err := s.ch.Select(s.context(ctx), &rows, "WITH kind IN ('broadcast', 'automation') AS marketing, tracked AND NOT (tracking_withdrawn_at"+isSet+") AS counted, delivery_state = 'sent' AS accepted SELECT "+day+
		`, toString(kind) AS Kind, countIf(accepted) AS Sent, countIf(delivery_state = 'unconfirmed') AS Unconfirmed, countIf(marketing AND counted AND accepted) AS Tracked,
		countIf(marketing AND counted AND accepted AND clicked_at`+isSet+`) AS Clicked, countIf(marketing AND NOT counted AND accepted) AS Untracked,
		countIf(marketing AND counted AND accepted AND opened_at`+isSet+") AS Opened FROM "+s.f(s.messages)+sent+
		" AND delivery_state IN ('sent', 'unconfirmed') AND kind IN ('broadcast', 'automation', 'transactional') GROUP BY kind, Day", args()...); err != nil {
		return nil, err
	}
	byDay, byKind, bounced, complained, opens := map[string]emailDay{}, map[string]map[string]emailDay{}, map[string]uint64{}, map[string]uint64{}, map[string]uint64{}
	for _, r := range rows {
		byDay[r.Day] = byDay[r.Day].plus(r)
		if byKind[r.Kind] == nil {
			byKind[r.Kind] = map[string]emailDay{}
		}
		byKind[r.Kind][r.Day] = r
	}
	for _, h := range hygiene {
		bounced[h.Day], complained[h.Day] = h.Bounced, h.Complained
	}
	for _, m := range machine {
		opens[m.Day] = m.Count
	}
	f := figures{}
	add := func(a, b uint64) uint64 { return a + b }
	for name, p := range map[string]reportday.Window{"current": w, "previous": w.Previous()} {
		t := reportday.Sum(p, byDay, emailDay.plus)
		f.add(name+".sent", t.Sent)
		f.add(name+".unconfirmed", t.Unconfirmed)
		for _, k := range []string{"broadcast", "automation", "transactional"} {
			f.add(name+"."+k, reportday.Sum(p, byKind[k], emailDay.plus).Sent)
		}
		f.add(name+".tracked", t.Tracked)
		f.add(name+".clicked", t.Clicked)
		f.add(name+".untracked", t.Untracked)
		f.add(name+".opened", t.Opened)
		f.add(name+".machine", reportday.Sum(p, opens, add))
		f.add(name+".bounced", reportday.Sum(p, bounced, add))
		f.add(name+".complained", reportday.Sum(p, complained, add))
	}
	for _, step := range w.Steps() {
		t := reportday.Sum(step, byDay, emailDay.plus)
		f.add(step.First()+".sent", t.Sent)
		f.add(step.First()+".opened", t.Opened)
		f.add(step.First()+".clicked", t.Clicked)
	}
	return f, nil
}

func revenueOnPostgres(ctx context.Context, in *instance, days int) (figures, error) {
	rep, err := in.reports.Revenue(ctx, in.scope, reportday.Last(days))
	if err != nil {
		return nil, err
	}
	f := figures{}
	f.add("first", rep.FirstOrderAt.UTC().UnixMicro())
	for name, p := range map[string]orders.RevenuePeriod{"current": rep.Current, "previous": rep.Previous} {
		f.add(name+".total", p.Total.Decimal())
		f.add(name+".credited", p.Credited.Decimal())
		f.add(name+".orders", p.Orders)
		f.add(name+".creditedOrders", p.CreditedOrders)
		for _, c := range p.CreditedByChannel {
			if c.CreditedOrders > 0 {
				f.add(name+"."+string(c.Channel), c.Credited.Decimal())
			}
		}
		for _, c := range p.OtherCurrencyOrders {
			f.add(name+"."+c.Currency, c.Orders)
		}
	}
	for _, p := range rep.Series {
		f.add(p.From+".amount", p.Amount.Decimal())
		f.add(p.From+".orders", p.Orders)
		f.add(p.From+".credited", p.Credited.Decimal())
	}
	return f, nil
}

type money struct {
	Amount decimal.Decimal
	Orders uint64
}

func (a money) plus(b money) money { return money{a.Amount.Add(b.Amount), a.Orders + b.Orders} }

func revenueOnStore(ctx context.Context, s *store, w reportday.Window) (figures, error) {
	both, zone := w.WithPrevious(), w.Loc.String()
	f := figures{}
	var first time.Time
	if err := s.ch.QueryRow(s.context(ctx), "SELECT min(occurred_at) FROM "+s.f(s.movements)+" WHERE workspace_id = 1 AND kind = 'completed'").Scan(&first); err != nil {
		return nil, err
	}
	f.add("first", first.UTC().UnixMicro())
	type row struct {
		Day, Channel, Currency string
		Credited               bool
		Amount                 decimal.Decimal
		Orders                 uint64
	}
	var rows []row
	// One read of both periods, every currency and the credited part: the credit is a column of the Order.
	if err := s.ch.Select(s.context(ctx), &rows, `SELECT toString(toDate(m.occurred_at, ?)) AS Day, toString(o.credited_channel) AS Channel, toString(m.currency) AS Currency, o.broadcast_id != 0 OR o.automation_id != 0 AS Credited,
		sum(m.change) AS Amount, countIf(m.kind = 'completed') AS Orders
		FROM (SELECT order_id, occurred_at, currency, change, kind FROM `+s.f(s.movements)+` WHERE workspace_id = 1 AND occurred_at >= fromUnixTimestamp64Micro(?) AND occurred_at < fromUnixTimestamp64Micro(?)) AS m
		LEFT JOIN (SELECT id, credited_channel, broadcast_id, automation_id FROM `+s.f(s.orders)+` WHERE workspace_id = 1 AND (broadcast_id != 0 OR automation_id != 0)) AS o ON o.id = m.order_id
		GROUP BY Day, Channel, Currency, Credited`, zone, both.Since.UnixMicro(), both.Until.UnixMicro()); err != nil {
		return nil, err
	}
	total, credited, channels, others := map[string]money{}, map[string]money{}, map[string]map[string]money{}, map[string]map[string]money{}
	into := func(m map[string]map[string]money, k string, r row) {
		if m[k] == nil {
			m[k] = map[string]money{}
		}
		m[k][r.Day] = m[k][r.Day].plus(money{r.Amount, r.Orders})
	}
	for _, r := range rows {
		if r.Currency != "USD" {
			into(others, r.Currency, r)
			continue
		}
		total[r.Day] = total[r.Day].plus(money{r.Amount, r.Orders})
		if r.Credited {
			credited[r.Day] = credited[r.Day].plus(money{r.Amount, r.Orders})
			into(channels, r.Channel, r)
		}
	}
	for name, p := range map[string]reportday.Window{"current": w, "previous": w.Previous()} {
		t, c := reportday.Sum(p, total, money.plus), reportday.Sum(p, credited, money.plus)
		f.add(name+".total", t.Amount)
		f.add(name+".credited", c.Amount)
		f.add(name+".orders", t.Orders)
		f.add(name+".creditedOrders", c.Orders)
		for k, m := range channels {
			if v := reportday.Sum(p, m, money.plus); v.Orders > 0 {
				f.add(name+"."+k, v.Amount)
			}
		}
		for k, m := range others {
			f.add(name+"."+k, reportday.Sum(p, m, money.plus).Orders)
		}
	}
	for _, step := range w.Steps() {
		t, c := reportday.Sum(step, total, money.plus), reportday.Sum(step, credited, money.plus)
		f.add(step.First()+".amount", t.Amount)
		f.add(step.First()+".orders", t.Orders)
		f.add(step.First()+".credited", c.Amount)
	}
	return f, nil
}
