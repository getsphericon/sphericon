// Package connectionsubscribersunchecked holds the part of a Contact's Erasure (ADR 0021) and of a merge
// (ADR 0128) that the foreign keys cannot do for the subscribers of the Connections. It harms a live
// Contact when it runs alone: the use cases internal/usecase/contacterasure and contactmerge run each
// owner's step in its order, in their one transaction, and build its Module; only a use case may import
// this one (ADR 0110).
package connectionsubscribersunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent/connectionsubscriber"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Module is the Connection subscriber step of a Contact's Erasure and of a merge.
type Module struct{}

// New builds the step.
func New() *Module { return &Module{} }

// EraseAddresses deletes the subscribers with the subject's addresses, inside the Erasure's transaction
// that s comes from: a service may have named one with another Contact, which had it before.
func (m *Module) EraseAddresses(ctx context.Context, s *scoped.Scoped, addresses []string) error {
	if len(addresses) == 0 {
		return nil
	}
	emails := make([]emailaddress.Address, len(addresses))
	for i, address := range addresses {
		emails[i] = emailaddress.Address(address)
	}
	_, err := s.ConnectionSubscriber().Delete().Where(connectionsubscriber.EmailIn(emails...)).Exec(ctx)
	return err
}

// MergeIn moves what the services said of the merged Contact's addresses to the survivor under both
// Contact locks (ADR 0128): a word for their Connection follows the address.
func (m *Module) MergeIn(ctx context.Context, s *scoped.Scoped, from, to int64) error {
	return s.ConnectionSubscriber().Update().Where(connectionsubscriber.ContactID(from)).SetContactID(to).Exec(ctx)
}
