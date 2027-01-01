package connections

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/newsender"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// NewSenders is where an account takes a new sender now: the Channels, or why on none. What the
// Provider's check of the account finds is not counted.
type NewSenders struct {
	Channels []channels.Channel
	Blocker  newsender.Blocker
}

// newSendersOf is the NewSenders of each row, at the cost of one query for any number of them.
func (m *Module) newSendersOf(ctx context.Context, s *scoped.Scoped, rows []*ent.Connection) ([]NewSenders, error) {
	ids := lo.Map(rows, func(row *ent.Connection, _ int) int64 { return row.ID })
	found, err := s.Integration().Query().Where(integration.ConnectionIDIn(ids...)).
		Select(integration.FieldConnectionID).All(ctx)
	if err != nil {
		return nil, err
	}
	taken := lo.SliceToMap(found, func(row *ent.Integration) (int64, bool) { return lo.FromPtr(row.ConnectionID), true })
	offers := map[providers.ID]providercatalog.ProviderSenders{}
	out := make([]NewSenders, len(rows))
	for i, row := range rows {
		of, read := offers[row.ProviderID]
		if !read {
			if of, err = m.catalog.SenderChannels(ctx, row.ProviderID); err != nil {
				return nil, err
			}
			offers[row.ProviderID] = of
		}
		out[i] = NewSenders{Channels: []channels.Channel{}, Blocker: newsender.Of(newsender.Account{
			ProviderAvailable: len(of.Channels) > 0,
			Paused:            row.Paused,
			OneSender:         of.PerAccount == providercatalog.SendersOne,
			HasSender:         taken[row.ID],
		})}
		if out[i].Blocker == newsender.None {
			out[i].Channels = of.Channels
		}
	}
	return out, nil
}
