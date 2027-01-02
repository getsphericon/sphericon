package main

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// spread is the median of repeated runs with the fastest and the slowest, in milliseconds.
type spread struct{ Median, Min, Max float64 }

func summarize(d []time.Duration) spread {
	s := slices.Clone(d)
	slices.Sort(s)
	ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
	if len(s) == 0 {
		return spread{}
	}
	return spread{ms(s[len(s)/2]), ms(s[0]), ms(s[len(s)-1])}
}

var idle = regexp.MustCompile(`([0-9.]+)% idle`)

// idleNow is the share of the processors, which the machine shares with others, that is idle.
func idleNow() float64 {
	b, _ := exec.Command("top", "-l", "2", "-n", "0", "-s", "1").Output()
	all := idle.FindAllStringSubmatch(string(b), -1)
	if len(all) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(all[len(all)-1][1], 64)
	return v
}

// idleBefore is what was idle before the case that is measured.
var idleBefore float64

// waitQuiet waits until the machine is idle while this program is, for a minute at most, unless -quiet is
// off. What was idle stands beside each result.
func waitQuiet() {
	for try := 0; ; try++ {
		idleBefore = idleNow()
		if !*quiet || idleBefore >= 75 || try == 8 {
			return
		}
		if try%10 == 9 {
			fmt.Println("  waiting for the machine to be quiet")
		}
		time.Sleep(6 * time.Second)
	}
}

type result struct {
	Kind, Label, Case, Events, Read string
	Count                           int
	Total                           spread
	// Of a whole count with sets: the answer of ClickHouse with its ids read, the copy of the ids into
	// Postgres, and the rest.
	Sets, Copy, Rest spread
	IDs              int
	MemoryMB         float64
	ReadRows         uint64
	ReadMB           float64
	Idle             float64
	Error            string `json:",omitempty"`
}

func show(r result) {
	r.Idle = idleBefore
	if r.Error != "" {
		fmt.Printf("%-24s %-26s ERROR %s\n", r.Case, r.Label, r.Error[:min(len(r.Error), 160)])
	} else {
		fmt.Printf("%-24s %-26s %8d  %8.0f ms (%.0f–%.0f)  sets %.0f copy %.0f rest %.0f  ids %d  mem %.0f MB read %d rows %.0f MB  idle %.0f%%\n",
			r.Case, r.Label, r.Count, r.Total.Median, r.Total.Min, r.Total.Max, r.Sets.Median, r.Copy.Median, r.Rest.Median, r.IDs, r.MemoryMB, r.ReadRows, r.ReadMB, r.Idle)
	}
	record(r)
}

// measureSegments measures the whole count a Member waits for, the app's own Segment preview without a Channel:
// on Postgres with sets nil, else with the Event and Order tests answered by sets.
func measureSegments(ctx context.Context, sets *store) error {
	in, err := newInstance(sets)
	if err != nil {
		return err
	}
	defer in.close()
	kind := "segment"
	if *full {
		kind = "preview"
	}
	for _, c := range cases() {
		if !chosen(c.name) {
			continue
		}
		waitQuiet()
		r := result{Kind: kind, Label: *label, Case: c.name}
		if sets != nil {
			r.Events, r.Read = sets.events, sets.read
		}
		var total, asked, copied, rest []time.Duration
		input := segments.PreviewInput{Condition: &c.condition}
		if *full {
			input.Channel, input.Sample = new(channels.Email), 10
		}
		n := *runs + 1
		if *cold {
			n = 1
		}
		for i := range n {
			postgres.IDSetTook = 0
			start := time.Now()
			counts, err := in.segments.Preview(ctx, in.scope, input)
			took := time.Since(start)
			if err != nil {
				r.Error = err.Error()
				break
			}
			r.Count = counts.Count
			if i == 0 && !*cold {
				continue
			}
			total = append(total, took)
			if sets != nil {
				asked, copied, rest = append(asked, sets.took), append(copied, postgres.IDSetTook), append(rest, took-sets.took-postgres.IDSetTook)
				r.IDs = sets.ids
			}
			if took > 30*time.Second && len(total) >= 3 {
				break
			}
		}
		r.Total, r.Sets, r.Copy, r.Rest = summarize(total), summarize(asked), summarize(copied), summarize(rest)
		if sets != nil && r.Error == "" {
			if err := sets.cost(ctx, &r); err != nil {
				return err
			}
		}
		show(r)
	}
	return nil
}

// cost is what the last answer's queries read and the most memory one of them took, as the server logged.
func (s *store) cost(ctx context.Context, r *result) error {
	if err := s.ch.Exec(ctx, "SYSTEM FLUSH LOGS"); err != nil {
		return err
	}
	var memory, rows, bytes uint64
	err := s.ch.QueryRow(ctx, "SELECT toUInt64(max(memory_usage)), toUInt64(sum(read_rows)), toUInt64(sum(ProfileEvents['ReadBufferFromFileDescriptorReadBytes'])) FROM system.query_log WHERE query_id IN ? AND type != 'QueryStart'", s.queries).
		Scan(&memory, &rows, &bytes)
	r.MemoryMB, r.ReadRows, r.ReadMB = float64(memory)/1e6, rows, float64(bytes)/1e6
	return err
}

// testsOf are the resolved Event and Order tests of a Condition, as the app asks them of the port.
func testsOf(ctx context.Context, in *instance, c testCase) ([]condition.SetTest, error) {
	var asked []condition.SetTest
	err := in.bus.WithinSnapshotTx(ctx, in.scope, func(ts *scoped.Scoped) error {
		_, err := condition.NewReadingSets(now, collector{&asked}).WithSetsOf(ctx, ts, c.condition)
		return err
	})
	return asked, err
}

type collector struct{ tests *[]condition.SetTest }

func (c collector) Sets(_ context.Context, _ int64, tests []condition.SetTest) (condition.SetAnswer, error) {
	*c.tests = tests
	return condition.SetAnswer{}, nil
}

// measureSets measures the queries of ClickHouse alone, their ids read.
func measureSets(ctx context.Context, s *store) error {
	in, err := newInstance(nil)
	if err != nil {
		return err
	}
	defer in.close()
	for _, c := range cases() {
		if !chosen(c.name) {
			continue
		}
		tests, err := testsOf(ctx, in, c)
		if err != nil {
			return err
		}
		waitQuiet()
		r := result{Kind: "sets", Label: *label, Case: c.name, Events: s.events, Read: s.read}
		var took []time.Duration
		n := *runs + 1
		if *cold {
			n = 1
		}
		for i := range n {
			if _, err := s.Sets(ctx, 1, tests); err != nil {
				r.Error = err.Error()
				break
			}
			if i > 0 || *cold {
				took = append(took, s.took)
			}
		}
		r.Total, r.IDs = summarize(took), s.ids
		r.Sets = r.Total
		if r.Error == "" {
			if err := s.cost(ctx, &r); err != nil {
				return err
			}
		}
		show(r)
	}
	return nil
}

// check compares the Contacts each Condition matches on both databases, id by id.
func check(ctx context.Context, s *store) error {
	pg, err := newInstance(s)
	if err != nil {
		return err
	}
	defer pg.close()
	bad := 0
	for _, c := range cases() {
		if !chosen(c.name) {
			continue
		}
		members := func(source condition.EventSets) ([]int64, error) {
			var ids []int64
			err := pg.bus.WithinSnapshotTx(ctx, pg.scope, func(ts *scoped.Scoped) error {
				m, err := condition.NewReadingSets(now, source).WithSetsOf(ctx, ts, c.condition)
				if err != nil {
					return err
				}
				p, err := m.Compile(ctx, ts, c.condition)
				if err != nil {
					return err
				}
				ids, err = ts.Contact().Query().Where(p).Order(ent.Asc(contact.FieldID)).IDs(ctx)
				return err
			})
			return ids, err
		}
		want, err := members(condition.CoreSets)
		if err != nil {
			return err
		}
		got, err := members(s)
		verdict := "equal"
		if err != nil {
			verdict = "ERROR " + err.Error()[:min(200, len(err.Error()))]
			bad++
		} else if !slices.Equal(want, got) {
			verdict = "DIFFERENT"
			bad++
		}
		fmt.Printf("%-24s %8d %8d  %s\n", c.name, len(want), len(got), verdict)
	}
	fmt.Printf("%s %s: %d differ\n", s.events, s.read, bad)
	return nil
}

// printSQL prints the query of each case with its arguments.
func printSQL(ctx context.Context, s *store) error {
	in, err := newInstance(nil)
	if err != nil {
		return err
	}
	defer in.close()
	for _, c := range cases() {
		if !chosen(c.name) {
			continue
		}
		tests, err := testsOf(ctx, in, c)
		if err != nil {
			return err
		}
		for _, t := range tests {
			q, err := s.query(1, t)
			if err != nil {
				return err
			}
			fmt.Printf("-- %s: %s (fails: %v)\n%s\n-- %v\n\n", c.name, c.about, q.failing, strings.Join(strings.Fields(q.sql), " "), q.args)
		}
	}
	return nil
}
