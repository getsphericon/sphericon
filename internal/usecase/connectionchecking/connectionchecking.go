// Package connectionchecking is the use case that checks a Connection for whoever looks at it (ADR 0102). What the
// check asks the Provider depends on a Warehouse feed of the Connection, which is kept above the modules that make it.
package connectionchecking

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
)

// UseCase checks a Connection.
type UseCase struct {
	integrations *integrations.Module
	feeds        *warehousefeeds.Module
}

// New builds the use case over the module that checks an account with its senders and the one that keeps the feeds.
func New(senders *integrations.Module, feeds *warehousefeeds.Module) *UseCase {
	return &UseCase{integrations: senders, feeds: feeds}
}

// Check is integrations.Module.CheckConnection, which asks about the Connection's Warehouse feed when it has one.
func (u *UseCase) Check(ctx context.Context, s *scoped.Scoped, id int64) (connections.CheckReport, error) {
	feed, err := u.feeds.TurnedOn(ctx, s, id)
	if err != nil {
		return connections.CheckReport{}, err
	}
	return u.integrations.CheckConnection(ctx, s, id, connections.FeedWanted(feed))
}
