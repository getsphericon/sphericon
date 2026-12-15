package events_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The bus reaches no catalogue, directly or through a package it imports, so a new message, field
// name or error code leaves it and its dependents as they were (ADR 0263). easement refuses a direct
// import; this catches a transitive one (a package of the kernel that imports validation).
func TestTheBusDependsOnNoCatalogue(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", "github.com/getsphericon/sphericon/internal/infra/events").Output()
	require.NoError(t, err)
	for dep := range strings.FieldsSeq(string(out)) {
		for _, catalogue := range []string{"i18n", "validation", "fieldname"} {
			require.NotEqual(t, "github.com/getsphericon/sphericon/internal/kernel/"+catalogue, dep, "the bus depends on the catalogue %s", catalogue)
		}
	}
}

// isEventPackage reports whether the import path is a context's event package (ADR 0263).
func isEventPackage(path string) bool {
	rest, inBus := strings.CutPrefix(path, "github.com/getsphericon/sphericon/internal/infra/events/")
	return (inBus && strings.HasSuffix(rest, "events") && !strings.Contains(rest, "/")) ||
		strings.HasPrefix(path, "github.com/getsphericon/sphericon/ee/insightevents")
}

// A package that uses only the machinery of the bus is rebuilt by no context's event package: its
// dependencies, direct or not, hold none of them, so a new event type rebuilds the readers of its
// context alone (ADR 0263). easement refuses the bus importing one; this reads the whole closure of
// the bus and of the packages beside it that publish or read no typed event.
func TestAPackageThatUsesOnlyTheMachineryDependsOnNoEventPackage(t *testing.T) {
	const root = "github.com/getsphericon/sphericon/internal/infra/"
	for _, pkg := range []string{"events", "events/eventsunchecked", "events/eventlogpage", "eventintake", "jobqueue"} {
		out, err := exec.CommandContext(t.Context(), "go", "list", "-deps", root+pkg).Output()
		require.NoError(t, err, pkg)
		require.Empty(t, slices.DeleteFunc(strings.Fields(string(out)), func(dep string) bool { return !isEventPackage(dep) }),
			"%s depends on an event package", pkg)
	}
}

// eventTypesDeclared are the receivers of the EventName methods the package's non-test files
// declare, sorted: the mark of a DomainEvent.
func eventTypesDeclared(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	var declared []string
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		require.NoError(t, err, name)
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name.Name != "EventName" {
				continue
			}
			recv := fn.Recv.List[0].Type
			if star, isPtr := recv.(*ast.StarExpr); isPtr {
				recv = star.X
			}
			if id, isIdent := recv.(*ast.Ident); isIdent {
				declared = append(declared, id.Name)
			}
		}
	}
	slices.Sort(declared)
	return declared
}

// The bus declares no event type but the two it names: AuditEntry, which every context publishes, and
// CollectedEvent, the customer's own Event (ADR 0263). A type with an EventName method belongs to a
// <context>events package, which registers it.
func TestTheBusDeclaresNoEventTypeButAuditEntryAndCollectedEvent(t *testing.T) {
	declared := eventTypesDeclared(t)
	require.Equal(t, []string{"AuditEntry", "CollectedEvent"}, declared,
		"an event type belongs to the <context>events package of the context that publishes it")
}

// A context's event package imports no other context's (ADR 0263): a type published from two contexts
// belongs to the one that observes it, and a fact of its own of the other is an event of its own.
func TestAContextsEventPackageImportsNoOtherContextsEvents(t *testing.T) {
	const root = "github.com/getsphericon/sphericon/internal/infra/events/"
	for _, pkg := range []string{"contactevents", "identityevents", "orchestrationevents", "sendingevents"} {
		out, err := exec.CommandContext(t.Context(), "go", "list", "-f", `{{join .Imports "\n"}}`, root+pkg).Output()
		require.NoError(t, err, pkg)
		require.Empty(t, slices.DeleteFunc(strings.Fields(string(out)), func(dep string) bool { return !isEventPackage(dep) }),
			"%s imports another context's events", pkg)
	}
}
