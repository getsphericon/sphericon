// Package connectionresuming is the use case that has what a Connection does by itself go on once the Connection was
// authorized again: its Warehouse feed (ADR 0417) and the reading of its ad spend (ADR 0427). The two are of
// different contexts, and the connections module, below both, knows neither.
package connectionresuming

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
)

// UseCase resumes the uses of a Connection.
type UseCase struct {
	feeds   *warehousefeeds.Module
	adSpend *adspendreadings.Module
}

// New builds the use case over the modules whose work a refused authorization stops.
func New(feeds *warehousefeeds.Module, adSpend *adspendreadings.Module) *UseCase {
	return &UseCase{feeds: feeds, adSpend: adSpend}
}

// Resume gives each use of the Connection that failed another try, the second one also when the first cannot be
// resumed. Resuming one that goes on already changes nothing, so a job may call it again.
func (u *UseCase) Resume(ctx context.Context, s *scoped.Scoped, connectionID int64) error {
	return errors.Join(u.feeds.GoOn(ctx, s, connectionID), u.adSpend.GoOn(ctx, s, connectionID))
}
