// Package webhookendpointsunchecked holds the Webhook delivery part of a Contact's Erasure. It is a
// step of a Contact's Erasure (ADR 0021), which harms a live Contact when it runs alone: the use
// case internal/usecase/contacterasure runs each owner's step in its order, in the one transaction
// of the Erasure; only a use case may import this one (ADR 0110). The webhookendpoints module does
// not import it.
package webhookendpointsunchecked

import (
	"context"
	"encoding/json"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
)

// Module holds the Webhook delivery part of a Contact's Erasure; the use case that runs it builds
// its own in its constructor (docs/architecture/modules.md, the unchecked operations).
type Module struct{}

// New builds the unchecked operations; they need nothing but the scope each call is given.
func New() *Module { return &Module{} }

// EraseInput is what an Erasure deletes kept deliveries by.
type EraseInput struct {
	// Destinations are the subject's address and phone number.
	Destinations []string
	// Holders are the other Contacts who had one of them before.
	Holders []int64
}

// EraseNaming deletes the kept Webhook deliveries whose body names one of the subject's Destinations
// and that are about no Contact or about one of the Holders. The deliveries about the erased Contact
// go with its row. One still queued is then not sent. Run it inside the Erasure's transaction.
func (m *Module) EraseNaming(ctx context.Context, s *scoped.Scoped, in EraseInput) error {
	if len(in.Destinations) == 0 {
		return nil
	}
	naming := make([]predicate.WebhookDelivery, 0, len(in.Destinations))
	for _, d := range in.Destinations {
		// As the body holds it: a JSON string of its own, so a longer address that ends the same is another.
		value, err := json.Marshal(d)
		if err != nil {
			return err
		}
		naming = append(naming, bodyHolds(value))
	}
	about := webhookdelivery.ContactIDIsNil()
	if len(in.Holders) > 0 {
		about = webhookdelivery.Or(about, webhookdelivery.ContactIDIn(in.Holders...))
	}
	_, err := s.WebhookDelivery().Delete().Where(about, webhookdelivery.Or(naming...)).Exec(ctx)
	return err
}

// bodyHolds matches a delivery whose signed body holds value, in any case: a customer's own Event is
// delivered with the address as they sent it.
func bodyHolds(value []byte) predicate.WebhookDelivery {
	return func(sel *sql.Selector) {
		// raw sql: ent has no predicate for a text inside a binary column.
		sel.Where(sql.P(func(b *sql.Builder) {
			b.WriteString("position(lower(").Arg(string(value)).WriteString("::text) IN lower(convert_from(").
				Ident(sel.C(webhookdelivery.FieldBody)).WriteString(", 'UTF8'))) > 0")
		}))
	}
}
