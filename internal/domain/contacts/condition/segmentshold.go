package condition

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// SegmentHeld is whether one Segment Condition holds (SegmentsHold): Err is ErrInvalid for one that
// does not compile, for which Held means nothing.
type SegmentHeld struct {
	Held bool
	Err  error
}

// SegmentsHold reads whether each Segment Condition of conds holds for the Contact, as a query of
// Contacts by Compile's predicate finds it, a NULL reading as no match: every Condition in one
// statement, compiled with one compiler, which reads the Workspace's catalogue once. One that does not
// compile is refused on its own and the others are read. A Contact that is gone holds none.
func (m *Module) SegmentsHold(ctx context.Context, s *scoped.Scoped, contactID int64, conds []conditiontree.Segment) ([]SegmentHeld, error) {
	out := make([]SegmentHeld, len(conds))
	read := &compiler{s: s, now: m.now()}
	var preds []judged
	var at []int
	for i, g := range conds {
		p, err := segmentGroup(ctx, read, g)
		if errors.Is(err, errStorage) {
			return nil, err
		}
		if err != nil {
			out[i].Err = invalid(err)
			continue
		}
		preds, at = append(preds, judged{held: p}), append(at, i)
	}
	if len(preds) == 0 {
		return out, nil
	}
	truths, err := readTruths(ctx, s, contactID, preds)
	if err != nil {
		return nil, fmt.Errorf("%w: read the Segments' Conditions: %w", errStorage, err)
	}
	if len(truths) == 0 {
		return out, nil
	}
	for k, i := range at {
		out[i].Held = truths[k] == conditiontree.TruthTrue
	}
	return out, nil
}
