package eeports

import (
	"context"

	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

// Provers is an Edition port.
type Provers interface {
	Prove(context.Context, *users.User) error
}

func Use(p Provers) {}
