package app_test

import (
	"bufio"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/do/v2"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// guardRoots are the app's backend, console and TypeSpec (ADR 0319).
var guardRoots = []string{"internal", "cmd", "config", "ent/schema", "src", "typespec"}

// The scan skips what ADR 0319 lets name a Provider: generated code, tests and fixtures, the
// Built-in provider's own implementation (the app's code for its own adapter), and the wiring that
// builds the embedded adapters into the app, the same files the ast-grep rule `adapter-import-is-wiring`
// lets import an adapter. `config` names the System sender's Provider (SPHERICON_SYSTEM_EMAIL_PROVIDER):
// an operator's deployment choice of the Instance's own outbound mail (ADR 0041), not a Provider of a
// Workspace, so the app's one literal of it is there and nowhere else.
var (
	guardSkipDirs = []string{
		"src/generated", "internal/testhelper", "internal/fixtures", "internal/infra/messaging/inbox",
		"src/locales", "internal/server/assets", "src/test",
		"internal/infra/messaging/registry", "internal/infra/messaging/smtp", "internal/infra/messaging/ses",
		"internal/infra/messaging/telegram", "internal/infra/messaging/systemmail",
		"config",
	}
	guardSkipName  = regexp.MustCompile(`(_test\.go|_gen\.go|\.gen\.ts|\.test\.tsx?|\.stories\.tsx|\.d\.ts)$`)
	guardSkipPath  = regexp.MustCompile(`(^|/)(testdata|__tests__|node_modules|generated|fixtures)(/|$)`)
	guardGenerated = regexp.MustCompile(`Code generated|@ts-nocheck`)
)

// TestNoProviderIdInTheApp keeps the app free of code for a particular Provider: the Provider ids
// of the installed adapters that send (an email, SMS, Telegram or WhatsApp Capability in the manifest) are read from their manifests, and none may appear in the app's code as a
// string literal or, in Go, as an identifier that is not a package of an adapter. A Channel's name
// is the app's own vocabulary, so an id that is also a Channel (telegram) is not searched for.
func TestNoProviderIdInTheApp(t *testing.T) {
	noDatabase(t)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	injector := app.Container(cfg)
	t.Cleanup(func() { app.ReportShutdown(injector.ShutdownWithContext(closeCtx(t))) })
	executor, err := do.Invoke[providerexec.Executor](injector)
	require.NoError(t, err)
	manifests, err := executor.ListProviders(t.Context())
	require.NoError(t, err)

	ids := sendingProviderIDs(manifests)
	require.NotEmpty(t, ids)
	require.Contains(t, ids, "smtp", "the installed manifests are read")

	found := scanApp(t, ids)
	require.Empty(t, strings.Join(found, "\n"), "a Provider id is the data of its manifest, never the app's code (ADR 0319)")
}

// sendingProviderIDs are the ids of the manifests that send, but a Channel's own name.
func sendingProviderIDs(manifests []*integrationv1.ProviderManifest) map[string]bool {
	channelNames := map[string]bool{}
	for _, c := range channels.All() {
		channelNames[string(c)] = true
	}
	ids := map[string]bool{}
	sends := []integrationv1.Capability{
		integrationv1.Capability_CAPABILITY_EMAIL_SEND, integrationv1.Capability_CAPABILITY_SMS_SEND,
		integrationv1.Capability_CAPABILITY_TELEGRAM_BOT, integrationv1.Capability_CAPABILITY_WHATSAPP_SEND,
	}
	for _, m := range manifests {
		sending := slices.ContainsFunc(m.GetCapabilities(), func(c integrationv1.Capability) bool { return slices.Contains(sends, c) })
		if id := m.GetProviderId(); sending && !channelNames[id] {
			ids[id] = true
		}
	}
	return ids
}

// scanApp is every hit of an id in the app's files.
func scanApp(t *testing.T, ids map[string]bool) (found []string) {
	t.Helper()
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	for _, dir := range guardRoots {
		require.NoError(t, filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			if d.IsDir() {
				if guardSkipPath.MatchString(rel) || slices.Contains(guardSkipDirs, rel) {
					return filepath.SkipDir
				}
				return nil
			}
			if guardSkipName.MatchString(rel) || guardSkipPath.MatchString(rel) {
				return nil
			}
			var hits []string
			switch filepath.Ext(path) {
			case ".go":
				hits = goHits(t, path, ids)
			case ".ts", ".tsx", ".tsp":
				hits = textHits(t, path, ids)
			}
			for _, h := range hits {
				found = append(found, rel+":"+h)
			}
			return nil
		}))
	}
	return found
}

func goHits(t *testing.T, path string, ids map[string]bool) []string {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	require.NoError(t, err)
	for _, c := range file.Comments {
		if guardGenerated.MatchString(c.Text()) && c.Pos() < file.Package {
			return nil
		}
	}
	adapters := map[string]bool{}
	for _, imp := range file.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		require.NoError(t, err)
		// The Built-in provider's own implementation is named by its package.
		if strings.HasPrefix(p, "github.com/getsphericon/integrations/") || strings.HasSuffix(p, "/internal/infra/messaging/inbox") {
			adapters[filepath.Base(p)] = true
			if imp.Name != nil {
				adapters[imp.Name.Name] = true
			}
		}
	}
	var hits []string
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ImportSpec:
			return false
		case *ast.BasicLit:
			if n.Kind == token.STRING {
				if s, err := strconv.Unquote(n.Value); err == nil && ids[s] {
					hits = append(hits, strconv.Itoa(fset.Position(n.Pos()).Line)+" "+n.Value)
				}
			}
		case *ast.SelectorExpr:
			// A Provider id an adapter package exports (`sharedses.ID`, `smtp.MailgunID`) is the id
			// under another spelling: importing an adapter is wiring, naming its id is not.
			if x, ok := n.X.(*ast.Ident); ok && adapters[x.Name] && strings.HasSuffix(n.Sel.Name, "ID") {
				hits = append(hits, strconv.Itoa(fset.Position(n.Pos()).Line)+" "+x.Name+"."+n.Sel.Name)
			}
		case *ast.Ident:
			if ids[strings.ToLower(n.Name)] && !adapters[n.Name] {
				hits = append(hits, strconv.Itoa(fset.Position(n.Pos()).Line)+" "+n.Name)
			}
		}
		return true
	})
	return hits
}

func textHits(t *testing.T, path string, ids map[string]bool) []string {
	t.Helper()
	f, err := os.Open(path)
	require.NoError(t, err)
	defer func() { require.NoError(t, f.Close()) }()
	// TypeSpec also names a value as a bare enum member; its comments are prose.
	tsp := filepath.Ext(path) == ".tsp"
	literal := regexp.MustCompile("[\"'`]([a-z0-9_-]+)[\"'`]")
	member := regexp.MustCompile(`^\s*([a-z0-9_]+)[,:;]`)
	var hits []string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for line := 1; scanner.Scan(); line++ {
		text := scanner.Text()
		if line <= 3 && guardGenerated.MatchString(text) {
			return nil
		}
		if tsp {
			if m := member.FindStringSubmatch(text); len(m) > 1 && ids[m[1]] {
				hits = append(hits, strconv.Itoa(line)+" "+m[0])
			}
		}
		for _, m := range literal.FindAllStringSubmatch(text, -1) {
			if ids[m[1]] {
				hits = append(hits, strconv.Itoa(line)+" "+m[0])
			}
		}
	}
	return hits
}
