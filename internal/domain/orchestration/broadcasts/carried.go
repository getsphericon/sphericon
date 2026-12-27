package broadcasts

import (
	"context"
	"log/slog"
	"sync"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/places"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

// carried is what the calls of each account were seen to carry (places.Carried), by the key of its
// places. It is this replica's own: its calls at once are too.
type carried struct {
	mu sync.Mutex
	of map[int64]places.Carried
}

func (c *carried) window(key int64, window int) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.of[key].Of(window)
}

func (c *carried) bounded() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.of) > 0
}

func (c *carried) change(key int64, change func(places.Carried) places.Carried) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.of == nil {
		c.of = map[int64]places.Carried{}
	}
	if next := change(c.of[key]); next.Jobs > 0 {
		c.of[key] = next
	} else {
		delete(c.of, key)
	}
}

// observe tells carried what the send of a Recipient of b met. The account is read only where it
// changes something: for a refusal, and for a send while some account is bounded. A failed read
// loses the observation and nothing else.
func (d *Delivery) observe(ctx context.Context, s *ent.Scoped, b *ent.Broadcast, res outboundmessages.Result) {
	answered := res.Outcome == outboundmessages.Sent
	if !res.NoPlace && (!answered || !d.carried.bounded()) {
		return
	}
	account, err := accountOf(ctx, s, b.Channel, b.IntegrationID)
	if err != nil {
		slog.WarnContext(ctx, "broadcast account not read", "error", err, "broadcast_id", b.ID)
		return
	}
	d.carried.change(placesKey(s.WorkspaceID(), account.name), func(c places.Carried) places.Carried {
		if res.NoPlace {
			return c.Refused(account.window, d.now())
		}
		return c.Answered()
	})
}
