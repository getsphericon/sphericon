package auditentries

import (
	"context"

	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

// Reader is an Edition type that fills a core port.
type Reader struct{}

func (*Reader) Prove(context.Context, *users.User) error { return nil }
