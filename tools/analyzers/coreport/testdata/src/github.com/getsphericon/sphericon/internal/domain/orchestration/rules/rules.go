package rules

import (
	"context"

	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
)

type Rule struct{}

type versioned struct{}

func (versioned) Publish(r *Rule) int { return 1 }

// Life passes the Rule's part of a listed interface.
func Life() *versioneddefinition.Lifecycle[*Rule, int] {
	return versioneddefinition.New[*Rule, int](versioned{})
}

type staff struct{}

func (staff) Lookup(ctx context.Context, address string) (string, bool, error) { return "", false, nil }

// Login fills the listed login.Store in a struct field.
func Login() *login.Module[string] {
	return login.New(login.Config[string]{Store: staff{}})
}
