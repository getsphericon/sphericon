package broadcasts

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/kernel/statistics"
)

// What a Split test's sample size is judged by (ADR 0152): the lift it should be able to see, and
// how far back the Workspace's click rate is read.
const (
	sampleLift       = 0.2
	recentClicksDays = 90
)

// SampleSize is a Split test's group against the size needed to see a lift of Lift on the Workspace's
// recent click rate (two-sided alpha 0.05, power 0.8). It advises and never blocks.
type SampleSize struct {
	// PerVariant is how many of the test share each Variant takes.
	PerVariant int
	// Needed is how many each Variant needs; nil while there is no recent click rate to lift.
	Needed *int
	// Lift is the relative lift on the click rate that Needed can see, 0.2 for 20%.
	Lift float64
}

// sampleSizeOf reads the sample size of b, loaded with its Variants, whose test share takes
// testRecipients: nil when it is no Split test or its audience cannot be counted. The recent click
// rate is that of the tracked Broadcast messages of b's Channel sent in the last recentClicksDays.
func (m *Module) sampleSizeOf(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast, testRecipients *int) (*SampleSize, error) {
	if !isSplitTest(b) || testRecipients == nil {
		return nil, nil
	}
	var rows []struct {
		Sent    int `json:"sent"`
		Clicked int `json:"clicked"`
	}
	err := s.OutboundMessage().Query().
		Where(
			outboundmessages.SentTracked(),
			outboundmessage.ChannelEQ(b.Channel),
			outboundmessage.BroadcastIDNotNil(),
			outboundmessage.SentAtGTE(m.now().Add(-recentClicksDays*24*time.Hour)),
		).
		Aggregate(ent.As(ent.Count(), "sent"), aggregates.CountSet(outboundmessage.FieldClickedAt, "clicked")).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("read the recent click rate: %w", err)
	}
	out := &SampleSize{PerVariant: *testRecipients / len(b.Edges.Variants), Lift: sampleLift}
	if len(rows) > 0 && rows[0].Sent > 0 {
		if needed := statistics.SampleSize(float64(rows[0].Clicked)/float64(rows[0].Sent), sampleLift); needed > 0 {
			out.Needed = &needed
		}
	}
	return out, nil
}
