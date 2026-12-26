package tier_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"

	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

// root is the repository the analyzers check, from this package's directory.
const root = "../../.."

func TestOfPlacesEachPackageInItsTier(t *testing.T) {
	cases := map[string]tier.Tier{
		"internal/app":                    tier.Wiring,
		"internal/server":                 tier.Wiring,
		"ee":                              tier.Wiring,
		"internal/api/site":               tier.Driver,
		"internal/api/site/resources":     tier.Driver,
		"ee/api/staff":                    tier.Driver,
		"internal/jobs":                   tier.Driver,
		"ee/jobs":                         tier.Driver,
		"internal/mcpserver":              tier.Driver,
		"cmd/sphericon":                   tier.Wiring,
		"internal/commandline/commands":   tier.Driver,
		"ee/commandline":                  tier.Driver,
		"internal/usecase/tagdeletion":    tier.UseCase,
		"ee/usecase/auditlogretention":    tier.UseCase,
		"internal/domain/contacts/tags":   tier.Domain,
		"ee/domain/insights/auditentries": tier.Domain,
		"internal/api/auth":               tier.Driver,
		"internal/infra/events":           tier.None,
		"internal/kernel/batch":           tier.None,
		"internal/serverless":             tier.None,
		"ee/licensekey":                   tier.None,
		"tools/seed":                      tier.None,
	}
	for rel, want := range cases {
		assert.Equal(t, want, tier.Of(tier.Module+rel), rel)
	}
	assert.Equal(t, tier.None, tier.Of("github.com/other/module/internal/app"))
}

func TestTheEditionIsEeAndEveryPackageBelowIt(t *testing.T) {
	assert.True(t, tier.IsEdition(tier.Module+"ee"))
	assert.True(t, tier.IsEdition(tier.Module+"ee/domain/insights/auditentries"))
	assert.False(t, tier.IsEdition(tier.Module+"internal/domain/identity/users"))
	assert.False(t, tier.IsEdition(tier.Module+"eefake"))
}

func TestOnlyHTTPDriversAreHandlers(t *testing.T) {
	assert.True(t, tier.IsHandler(tier.Module+"internal/api/tracking"))
	assert.True(t, tier.IsHandler(tier.Module+"ee/api/staff"))
	assert.True(t, tier.IsHandler(tier.Module+"ee/api/service"))
	assert.False(t, tier.IsHandler(tier.Module+"internal/api/auth"))
	assert.False(t, tier.IsHandler(tier.Module+"internal/jobs"))
	assert.False(t, tier.IsHandler(tier.Module+"internal/commandline/commands"))
}

// TestTheTiersAgreeWithEasementLayers reads easement.yml: each root the statement names is a
// component of `layers`; a row of `layers` that holds a driver holds only drivers, one that holds a use case or a domain module only
// those; and going down `layers` the tiers keep their order, wiring, drivers, use cases, domain.
func TestTheTiersAgreeWithEasementLayers(t *testing.T) {
	cfg := readEasement(t)

	assert.Empty(t, undeclared(cfg), "layers names components that components does not declare")
	assert.Empty(t, rowDisagreements(cfg), "rows of layers that disagree with the tiers")
	assert.Empty(t, missingRoots(cfg), "roots the tiers name that no component of layers holds")
}

// rowRoots are the roots of the components in a row of layers.
func rowRoots(cfg easement, row names) []string {
	var roots []string
	for _, name := range row {
		for _, in := range cfg.Components[name].In {
			roots = append(roots, globRoot(in))
		}
	}
	return roots
}

// rowTiers is the tier of each root of each component in a row of layers.
func rowTiers(cfg easement, row names) []tier.Tier {
	roots := rowRoots(cfg, row)
	tiers := make([]tier.Tier, 0, len(roots))
	for _, root := range roots {
		tiers = append(tiers, tier.Of(tier.Module+root))
	}
	return tiers
}

func undeclared(cfg easement) []string {
	var missing []string
	for _, row := range cfg.Layers {
		for _, name := range row {
			if _, ok := cfg.Components[name]; !ok {
				missing = append(missing, name)
			}
		}
	}
	return missing
}

// rowDisagreements describes each row of layers that mixes tiers, or sits above a tier it belongs
// below. A row of no tier the statement names (the shared code of the surfaces' generated packages,
// the infrastructure, the kernel) is skipped.
func rowDisagreements(cfg easement) []string {
	var bad []string
	rank := tier.None
	for i, row := range cfg.Layers {
		tiers := rowTiers(cfg, row)
		known := slices.DeleteFunc(slices.Clone(tiers), func(t tier.Tier) bool { return t == tier.None })
		if len(known) == 0 {
			continue
		}
		distinct := slices.Compact(slices.Sorted(slices.Values(tiers)))
		allowed := []tier.Tier{known[0]}
		if slices.Contains(known, tier.Driver) {
			allowed = []tier.Tier{tier.Driver}
		}
		if slices.ContainsFunc(distinct, func(t tier.Tier) bool { return !slices.Contains(allowed, t) }) {
			bad = append(bad, fmt.Sprintf("row %d (%v) mixes tiers %v", i, row, distinct))
		}
		if slices.Min(known) < rank {
			bad = append(bad, fmt.Sprintf("row %d (%v) sits above a tier it belongs below", i, row))
		}
		rank = max(rank, slices.Max(known))
	}
	return bad
}

// missingRoots leaves out the Edition's roots: its module has an easement.yml of its own.
func missingRoots(cfg easement) []string {
	roots := make([]string, 0, len(cfg.Layers))
	for _, row := range cfg.Layers {
		roots = append(roots, rowRoots(cfg, row)...)
	}
	var missing []string
	for _, tr := range []tier.Tier{tier.Wiring, tier.Driver, tier.UseCase, tier.Domain} {
		for _, r := range tier.Roots(tr) {
			if !tier.IsEdition(tier.Module+r) && !slices.ContainsFunc(roots, func(c string) bool { return c == r || strings.HasPrefix(c, r+"/") }) {
				missing = append(missing, r)
			}
		}
	}
	return missing
}

type easement struct {
	Components map[string]struct {
		In names `yaml:"in"`
	} `yaml:"components"`
	Layers []names `yaml:"layers"`
}

// names is a YAML value that is one string or a list of them.
type names []string

func (n *names) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		*n = names{value.Value}
		return nil
	}
	var list []string
	if err := value.Decode(&list); err != nil {
		return err
	}
	*n = list
	return nil
}

func readEasement(t *testing.T) easement {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "easement.yml"))
	require.NoError(t, err)
	var cfg easement
	require.NoError(t, yaml.Unmarshal(data, &cfg))
	require.NotEmpty(t, cfg.Layers)
	return cfg
}

// globRoot is the directory a component's pattern starts from: its segments before the first one
// that holds a wildcard.
func globRoot(pattern string) string {
	var segs []string
	for seg := range strings.SplitSeq(pattern, "/") {
		if strings.ContainsAny(seg, "*?[{") {
			break
		}
		segs = append(segs, seg)
	}
	return strings.Join(segs, "/")
}

func TestContextOfDomainPackages(t *testing.T) {
	assert.Equal(t, "contacts", tier.ContextOf(tier.Module+"internal/domain/contacts/tags"))
	assert.Equal(t, "insights", tier.ContextOf(tier.Module+"ee/domain/insights/auditentries"))
	assert.Empty(t, tier.ContextOf(tier.Module+"internal/usecase/signup"))
	assert.Empty(t, tier.ContextOf(tier.Module+"internal/domain/contactsfake/tags"))
	assert.Empty(t, tier.ContextOf("github.com/other/module/ee/domain/identity"))
}

func TestContextMayDependOnItselfOrALowerContext(t *testing.T) {
	assert.True(t, tier.MayDependOn("contacts", "contacts"))
	assert.True(t, tier.MayDependOn("contacts", "identity"))
	assert.False(t, tier.MayDependOn("contacts", "sending"))
	assert.False(t, tier.MayDependOn("unknown", "identity"))
	assert.False(t, tier.MayDependOn("contacts", ""))
}

// Layers lists the highest context first. Several adjacent rows may subdivide the same context.
func TestContextOrderAgreesWithEasementLayers(t *testing.T) {
	cfg := readEasement(t)
	var order []string
	for _, row := range cfg.Layers {
		contexts := domainContexts(t, rowRoots(cfg, row))
		others := slices.DeleteFunc(slices.Clone(contexts), func(context string) bool { return context == contexts[0] })
		require.Empty(t, others, "layer %v mixes domain contexts %v", row, contexts)
		order = append(order, contexts...)
	}
	slices.Reverse(order)
	assert.Equal(t, tier.Contexts(), slices.Compact(order))
}

func domainContexts(t *testing.T, roots []string) []string {
	t.Helper()
	var contexts []string
	for _, root := range roots {
		path := tier.Module + root
		// A glob that stops at the domain tree itself (domain-stateless, `internal/domain/*/stateless/**`)
		// spans every context: its row sits below them all and names none.
		if filepath.Base(root) == "domain" {
			continue
		}
		if tier.IsDomain(path) {
			context := tier.ContextOf(path)
			require.NotEmpty(t, context, "unrecognized domain context of %s", root)
			contexts = append(contexts, context)
		}
	}
	return slices.Compact(contexts)
}
