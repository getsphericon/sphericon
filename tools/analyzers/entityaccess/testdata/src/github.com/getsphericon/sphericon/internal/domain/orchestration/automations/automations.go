package automations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
)

// The owner binds its store, the one the lifecycle writes through.
func store(s *ent.Scoped) *ent.AutomationVersionedStore { return s.Automation().VersionedStore() }

func draft(ctx context.Context, s *ent.Scoped) error { return store(s).CompareAndSwap(ctx, 1, 2) }
