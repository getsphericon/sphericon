package sendingplaces

import (
	"sync"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/places"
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
