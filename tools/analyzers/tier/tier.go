// Package tier is the one statement of the backend's tiers that the analyzers read (ADR 0102,
// ADR 0111): which packages are the wiring, the drivers, the use cases and the domain. It names the
// roots of the components that easement.yml orders in `layers`, and a test checks the two agree, so a
// new driver or a moved tier changes both or fails.
//
// The Edition is a Go module of its own at the import path tier.Module+"ee", with the core's shape. Its
// code is not in this repository; the analyzers check it as they check the core.
//
// The drivers receive input from outside the program: an HTTP handler of a surface or of a public
// endpoint with the security handlers, the Problem mapping and the modules the surfaces share (which
// easement puts in a row below the other drivers so that they can import them), MCP, the job runners
// and the command line. The wiring builds the program and handles no input: the composition root, the
// router with its middleware (internal/server), the main of the binary (cmd/sphericon), the
// Edition's wiring (ee/wiring) and the Edition itself (ee/ee.go).
//
// It also names the packages of the module that hold no code an analyzer checks as the product's:
// the generated ent package and the test code outside `_test.go` files.
package tier

import (
	"slices"
	"strings"
)

// Module is the import path of the repository's Go module, with its trailing slash.
const Module = "github.com/getsphericon/sphericon/"

// Tier is where a package sits; None is a package of no tier named here (the shared surface code,
// the generated packages, the infrastructure, the kernel, a tool).
type Tier int

const (
	None Tier = iota
	Wiring
	Driver
	UseCase
	Domain
)

// handlers are the drivers that answer an HTTP request: the API surfaces, the OAuth server, the
// public endpoints with no contract (the tracked links, the Ingest hook, the edge's TLS question, the
// image route) and the Edition's surfaces.
var handlers = []string{
	"internal/api/site",
	"internal/api/external",
	"internal/api/collect",
	"internal/api/forms",
	"internal/api/staff",
	"internal/api/oauth",
	"internal/api/tracking",
	"internal/api/hooks",
	"internal/api/sources",
	"internal/api/tlsask",
	"internal/api/media",
	"ee/api",
}

// drivers are every package that receives input from outside the program: the handlers with the
// security handlers, the Problem mapping and the modules they share, the intake record, MCP, the job runners of the
// core and of the Edition, and their command lines.
var drivers = append([]string{
	"internal/api/auth",
	"internal/api/problem",
	"internal/api/surface",
	"internal/api/intakerecord",
	"internal/mcpserver",
	"internal/jobs",
	"ee/jobs",
	"internal/commandline",
	"ee/commandline",
}, handlers...)

// wiring builds the program: the composition root, the router, the test harnesses, the doctor, the
// health check, the Edition's wiring and the main of the binary. The Edition is the package ee alone (edition), not the tree under it.
var wiring = []string{
	"internal/app",
	"internal/server",
	"internal/testhelper",
	"internal/doctor",
	"internal/healthcheck",
	"ee/wiring",
	"ee/eetest",
	"cmd/sphericon",
}

// edition is the Edition's assembly, ee/ee.go.
const edition = "ee"

var useCases = []string{"internal/usecase", "ee/usecase"}

var domain = []string{"internal/domain", "ee/domain"}

// contexts run from the bottom of the domain to the top (ADR 0102, ADR 0194).
var contexts = []string{"identity", "contacts", "content", "sending", "orchestration", "insights", "instance"}

// Contexts lists the domain contexts from lowest to highest.
func Contexts() []string { return slices.Clone(contexts) }

// ContextOf is the domain context of a core or Edition package, or "" for a package outside them.
func ContextOf(path string) string {
	for _, root := range domain {
		if rel, ok := strings.CutPrefix(path, Module+root+"/"); ok {
			name, _, _ := strings.Cut(rel, "/")
			if slices.Contains(contexts, name) {
				return name
			}
		}
	}
	return ""
}

// MayDependOn reports whether both contexts are known and the dependency is in the same or a lower context.
func MayDependOn(from, dependency string) bool {
	target := slices.Index(contexts, dependency)
	return target >= 0 && slices.Index(contexts, from) >= target
}

// testOrGenerated are the generated ent package, the test harnesses (which only tests import) and the
// end-to-end suite behind its build tag.
var testOrGenerated = []string{"ent", "internal/testhelper", "ee/eetest", "e2e"}

// Of is the tier of the package at the import path.
func Of(path string) Tier {
	rel, ok := strings.CutPrefix(path, Module)
	if !ok {
		return None
	}
	switch {
	case rel == edition || under(rel, wiring):
		return Wiring
	case under(rel, drivers):
		return Driver
	case under(rel, useCases):
		return UseCase
	case under(rel, domain):
		return Domain
	}
	return None
}

// IsDriver holds for a package that receives input from outside the program.
func IsDriver(path string) bool { return Of(path) == Driver }

// IsHandler holds for a driver that answers an HTTP request.
func IsHandler(path string) bool { return In(path, handlers...) }

// IsUseCase holds for a package of either use case tier.
func IsUseCase(path string) bool { return Of(path) == UseCase }

// IsDomain holds for a package of either domain tier.
func IsDomain(path string) bool { return Of(path) == Domain }

// IsCore holds for a package of the domain or the use case tier, of either edition: what a driver
// calls.
func IsCore(path string) bool {
	t := Of(path)
	return t == UseCase || t == Domain
}

// Roots are the directories, relative to the repository, that the statement names for the tier.
func Roots(t Tier) []string {
	switch t {
	case Wiring:
		return append([]string{edition}, wiring...)
	case Driver:
		return slices.Clone(drivers)
	case UseCase:
		return slices.Clone(useCases)
	case Domain:
		return slices.Clone(domain)
	case None:
	}
	return nil
}

// IsEdition holds for a package of the Edition: ee/ee.go or a package below it.
func IsEdition(path string) bool { return In(path, edition) }

// IsTestOrGenerated holds for the generated ent package and for a package of test code outside
// `_test.go` files: the test harness and the end-to-end suite.
func IsTestOrGenerated(path string) bool { return In(path, testOrGenerated...) }

// In holds for the package at path when it is one of the module's packages roots or a package below
// one.
func In(path string, roots ...string) bool {
	rel, ok := strings.CutPrefix(path, Module)
	return ok && under(rel, roots)
}

// under holds for rel or a package below it in one of roots.
func under(rel string, roots []string) bool {
	return slices.ContainsFunc(roots, func(root string) bool { return rel == root || strings.HasPrefix(rel, root+"/") })
}
