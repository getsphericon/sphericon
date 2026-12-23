package coupling

import (
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

// Module is a domain module or a use case, by its directory in the repository, such as
// `internal/domain/sending/holds`. The packages below it (`holds/holdsunchecked`) are part of it,
// and a stateless rule is a module of its own (`internal/domain/sending/stateless/sendpolicy`).
type Module string

// Context is the domain context of the module, or "" for a use case.
func (m Module) Context() string { return tier.ContextOf(tier.Module + string(m)) }

// ModuleOf is the module that holds dir, a directory of the repository, or "" when none does.
func ModuleOf(dir string) Module {
	for _, root := range slices.Concat(tier.Roots(tier.Domain), tier.Roots(tier.UseCase)) {
		rel, ok := strings.CutPrefix(dir, root+"/")
		if !ok {
			continue
		}
		parts := strings.Split(rel, "/")
		depth := 1
		if tier.ContextOf(tier.Module+dir) != "" {
			depth = 2
		}
		if depth == 2 && len(parts) > 1 && parts[1] == "stateless" {
			depth = 3
		}
		if len(parts) < depth {
			return ""
		}
		return Module(root + "/" + strings.Join(parts[:depth], "/"))
	}
	return ""
}
