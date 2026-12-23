// Package coupling finds the coupling between domain modules that the import rules allow and a
// reader of the imports does not see: the hidden cycles, where a module reads the table of a module
// that imports it (ADR 0194 leaves reads within a context free), and the modules that change in the
// same commits.
package coupling

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/tools/analyzers/entityaccess"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

// Report is what Read found in a context.
type Report struct {
	Since  string
	Cycles []Cycle
	Pairs  []Pair
}

// Read reports on the domain context of the repository at root, or on the whole domain when it is
// "", with the history since the moment, as git log --since takes it.
func Read(ctx context.Context, root, domain, since string) (Report, error) {
	if domain != "" && !slices.Contains(tier.Contexts(), domain) {
		return Report{}, fmt.Errorf("unknown context %q: it is one of %s", domain, strings.Join(tier.Contexts(), ", "))
	}
	code, err := Load(ctx, root, "./internal/domain/...", "./internal/usecase/...", "./ee/domain/...", "./ee/usecase/...")
	if err != nil {
		return Report{}, err
	}
	log, err := history(ctx, root, since)
	if err != nil {
		return Report{}, err
	}
	in := func(m Module) bool { return domain == "" || m.Context() == domain }
	return Report{
		Since: since,
		Cycles: slices.DeleteFunc(HiddenCycles(code, entityaccess.Owners()), func(c Cycle) bool {
			return !in(c.Owner) || !in(c.Reader)
		}),
		Pairs: slices.DeleteFunc(ChangedTogether(log, code), func(p Pair) bool { return !in(p.A) && !in(p.B) }),
	}, nil
}

// String is the report as text.
func (r Report) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Hidden cycles: %d\n", len(r.Cycles))
	for _, c := range r.Cycles {
		how := "imports"
		if !c.Direct {
			how = "imports, through others,"
		}
		fmt.Fprintf(&b, "\n%s %s %s, which reads its %s\n", c.Owner, how, c.Reader, strings.Join(c.Entities, ", "))
		for _, place := range c.Places {
			fmt.Fprintf(&b, "  %s\n", place)
		}
	}
	fmt.Fprintf(&b, "\nChanged together since %s: the commits of both, of those of the one that changed less\n\n", r.Since)
	for _, p := range r.Pairs {
		fmt.Fprintf(&b, "%3d of %-3d  %s  %s\n", p.Together, p.Rarer, p.A, p.B)
	}
	return b.String()
}
