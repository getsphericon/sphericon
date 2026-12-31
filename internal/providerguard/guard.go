// Package providerguard checks the handwritten application sources for dependencies on external adapters.
package providerguard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"go.yaml.in/yaml/v4"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

const docsRegistry = "internal/kernel/docslinks/links.json"

// referenceData are the files of the app's reference data that name brands which are Providers too:
// facts about the outside world that hold with no Provider connected, which nothing branches on by
// Provider (ADR 0319).
var referenceData = map[string]string{
	"internal/domain/contacts/stateless/adlinks/links.yml":                   "the link suffix of each ad platform, connected or not",
	"internal/domain/contacts/stateless/visitsource/lists/PassThrough.yml":   "the hosts a person only passes through on the way to a site",
	"internal/domain/contacts/stateless/visitsource/lists/SearchEngines.yml": "the search engines a referrer may be",
}

var sourceRoots = []string{"cmd", "config", "deploy", "ent/schema", "internal", "locales", "src", "typespec"}
var deploymentFiles = []string{"Dockerfile", "Dockerfile.release", "compose.yaml"}
var testDirs = []string{"internal/fixtures", "internal/testhelper", "src/test"}
var generatedOrTest = regexp.MustCompile(`(_test\.go|_gen\.go|\.gen\.ts|\.test\.tsx?|\.stories\.tsx|\.d\.ts)$`)
var providerWord = regexp.MustCompile(`(?i)\b(?:provider\w*|adapter\w*)\b`)
var sourceWord = regexp.MustCompile(`(?i)\b\w*(?:platform|namespace|datasource|eventsource)\w*\b`)
var envName = regexp.MustCompile(`\bSPHERICON_[A-Z][A-Z0-9_]*\b`)
var quotedText = regexp.MustCompile(`"([^"\\]*(?:\\.[^"\\]*)*)"|'([^'\\]*(?:\\.[^'\\]*)*)'|` + "`([^`]*)`")
var switchHeading = regexp.MustCompile(`^switch\s*\((.*)\)\s*\{`)
var enumHeading = regexp.MustCompile(`\benum\s+(\w+)`)
var enumMember = regexp.MustCompile(`^\s*([\w-]+)\s*[,;:=]`)
var endpoint = regexp.MustCompile(`(?i)(?:https?|smtps?)://[\w.:-]+`)

// These names also describe an app vocabulary word, protocol, ordinary English word, the app's own
// database (PostgreSQL), or the tag of its Service credentials (smsc). Require Provider context to
// recognize those spellings outside DNS names.
func ambiguous(name string) bool {
	_, channel := channels.Parse(name)
	return channel || slices.Contains([]string{
		"whatsapp", "make", "meta", "postgres", "postgresql", "resend", "segment", "ses", "smsc", "smtp",
	}, name)
}

type matcher struct {
	ids     map[string]bool
	sources map[string]bool
	brands  *regexp.Regexp
	// exactTerms are the Provider's own words that only their exact spelling tells from an ordinary word.
	exactTerms *regexp.Regexp
}

// Scan reports handwritten app sources that hardcode external Provider behavior.
func Scan(tree fs.FS, manifests []*v1.ProviderManifest) ([]string, error) {
	m := newMatcher(manifests)
	var findings []string
	err := fs.WalkDir(tree, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		deployment := slices.Contains(deploymentFiles, name) || strings.HasPrefix(name, "deploy/")
		inScope := deployment || slices.ContainsFunc(sourceRoots, func(root string) bool {
			return name == root || strings.HasPrefix(name, root+"/")
		})
		if entry.IsDir() {
			if slices.Contains(testDirs, name) || skipDirectory(entry.Name()) {
				return fs.SkipDir
			}
			if name == "." || inScope || slices.ContainsFunc(sourceRoots, func(root string) bool {
				return strings.HasPrefix(root, name+"/")
			}) {
				return nil
			}
			return fs.SkipDir
		}
		// The check contains the fixture paths and vocabulary exceptions it enforces.
		if !inScope || generatedOrTest.MatchString(name) || name == "internal/providerguard/guard.go" || referenceData[name] != "" {
			return nil
		}
		if !scannedFile(name, deployment) {
			return nil
		}
		data, err := fs.ReadFile(tree, name)
		if err != nil {
			return err
		}
		if bytes.HasPrefix(data, []byte("// Code generated")) || bytes.HasPrefix(data, []byte("// @ts-nocheck")) {
			return nil
		}
		if name == docsRegistry {
			hits, err := m.scanDocs(data)
			findings = append(findings, hits...)
			return err
		}
		if path.Ext(name) == ".go" {
			hits, err := m.scanGo(name, data)
			if err != nil {
				return err
			}
			findings = append(findings, hits...)
			return nil
		}
		if isYAML(name) && strings.HasPrefix(name, "internal/") {
			hits, err := m.scanYAML(name, data)
			findings = append(findings, hits...)
			return err
		}
		findings = append(findings, m.scanText(name, data, deployment || strings.HasPrefix(name, "config/"))...)
		return nil
	})
	return findings, err
}

// The registry of the Docs links lists no Provider: a Provider's guide is named by its manifest
// (ADR 0422).
func (m matcher) scanDocs(data []byte) ([]string, error) {
	var links map[string]string
	if err := json.Unmarshal(data, &links); err != nil {
		return nil, err
	}
	var hits []string
	for id, guide := range links {
		if strings.HasPrefix(id, "integration-") || strings.HasPrefix(guide, "/docs/integrations/") ||
			m.valueIsProvider(id, true, false) || m.valueIsProvider(guide, false, false) {
			hits = append(hits, fmt.Sprintf("%s: %q %q", docsRegistry, id, guide))
		}
	}
	slices.Sort(hits)
	return hits, nil
}

func skipDirectory(base string) bool {
	switch base {
	case "testdata", "__tests__", "fixtures", "generated", "node_modules":
		return true
	default:
		return false
	}
}

func newMatcher(manifests []*v1.ProviderManifest) matcher {
	m := matcher{ids: make(map[string]bool), sources: make(map[string]bool)}
	var brands, exactTerms []string
	for _, manifest := range manifests {
		id := strings.ToLower(manifest.GetProviderId())
		if id == "" {
			continue
		}
		m.ids[id] = true
		m.sources[id] = manifest.GetDataSource() != nil
		if !ambiguous(id) {
			brands = append(brands, regexp.QuoteMeta(id))
		} else if acronym := strings.ToUpper(id); strings.HasSuffix(manifest.GetDisplayName(), " "+acronym) {
			// "Amazon SES" shortened to "SES". A name that is the acronym alone, as "SMTP", is a protocol's too.
			exactTerms = append(exactTerms, regexp.QuoteMeta(acronym))
		}
		for _, permission := range []string{manifest.GetMailFromPermission(), manifest.GetSendQuotaPermission()} {
			if permission != "" {
				exactTerms = append(exactTerms, regexp.QuoteMeta(permission))
			}
		}
		if name := manifest.GetDisplayName(); name != "" && !strings.EqualFold(name, id) && !ambiguous(strings.ToLower(name)) {
			brands = append(brands, regexp.QuoteMeta(name))
		}
	}
	if len(brands) > 0 {
		m.brands = regexp.MustCompile(`(?i)\b(?:` + strings.Join(brands, "|") + `)\b`)
	}
	if len(exactTerms) > 0 {
		m.exactTerms = regexp.MustCompile(`\b(?:` + strings.Join(exactTerms, "|") + `)\b`)
	}
	return m
}

func (m matcher) valueIsProvider(value string, inProviderContext, inSourceContext bool) bool {
	lower := strings.ToLower(value)
	if id, ok := strings.CutPrefix(lower, "/docs/integrations/"); ok && m.ids[strings.Trim(id, "/")] {
		return true
	}
	if m.ids[lower] && (inProviderContext || (inSourceContext && m.sources[lower]) || !ambiguous(lower)) {
		return true
	}
	if m.brands != nil && m.brands.MatchString(value) {
		return true
	}
	if m.exactTerms != nil && m.exactTerms.MatchString(value) {
		return true
	}
	for _, env := range envName.FindAllString(value, -1) {
		for id := range m.ids {
			if strings.Contains("_"+strings.ToLower(env)+"_", "_"+strings.ReplaceAll(id, "-", "_")+"_") {
				return true
			}
		}
	}
	for _, endpointURL := range endpoint.FindAllString(value, -1) {
		u, err := url.Parse(endpointURL)
		if err != nil {
			continue
		}
		for label := range strings.SplitSeq(strings.ToLower(u.Hostname()), ".") {
			if m.ids[label] || (m.brands != nil && m.brands.MatchString(label)) {
				return true
			}
		}
	}
	return false
}

func (m matcher) scanGo(name string, data []byte) ([]string, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, name, data, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	lines := bytes.Split(data, []byte("\n"))
	var hits []string
	ast.PreorderStack(file, nil, func(node ast.Node, ancestors []ast.Node) bool {
		line := set.Position(node.Pos()).Line
		report := func(value string) {
			hits = append(hits, fmt.Sprintf("%s:%d %s", name, line, value))
		}
		switch node := node.(type) {
		case *ast.ImportSpec:
			if strings.HasPrefix(strings.Trim(node.Path.Value, "`\""), "github.com/getsphericon/integrations/providers/") {
				report(node.Path.Value)
			}
			return false
		case *ast.BasicLit:
			if node.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(node.Value)
			if err != nil {
				return true
			}
			providerContext := providerWord.Match(lines[line-1])
			sourceContext := sourceWord.Match(lines[line-1])
			for _, ancestor := range ancestors {
				if branch, ok := ancestor.(*ast.SwitchStmt); ok && branch.Tag != nil {
					tag := data[set.Position(branch.Tag.Pos()).Offset:set.Position(branch.Tag.End()).Offset]
					providerContext = providerContext || providerWord.Match(tag)
					sourceContext = sourceContext || sourceWord.Match(tag)
				}
			}
			for _, item := range append([]string{value}, quotedValues(value)...) {
				if m.valueIsProvider(item, providerContext, sourceContext) {
					report(node.Value)
					break
				}
			}
		}
		return true
	})
	return hits, nil
}

func (m matcher) scanText(name string, data []byte, config bool) []string {
	var hits []string
	var enumName string
	type switchScope struct {
		depth           int
		providerContext bool
		sourceContext   bool
	}
	var switches []switchScope
	depth := 0
	for i, line := range bytes.Split(data, []byte("\n")) {
		text := strings.TrimSpace(string(line))
		if strings.HasPrefix(text, "//") || strings.HasPrefix(text, "*") || strings.HasPrefix(text, "/*") {
			continue
		}
		if heading := enumHeading.FindStringSubmatch(text); heading != nil {
			enumName = heading[1]
		}
		if text == "}" {
			enumName = ""
		}
		context := providerWord.MatchString(text) || providerWord.MatchString(enumName)
		sourceContext := sourceWord.MatchString(text) || sourceWord.MatchString(enumName)
		values := quotedValues(text)
		if config {
			values = append(values, envName.FindAllString(text, -1)...)
		}
		if path.Ext(name) == ".ts" || path.Ext(name) == ".tsx" {
			code := quotedText.ReplaceAllString(text, "")
			if heading := switchHeading.FindStringSubmatch(code); heading != nil {
				switches = append(switches, switchScope{depth: depth + 1, providerContext: providerWord.MatchString(heading[1]), sourceContext: sourceWord.MatchString(heading[1])})
			}
			if n := len(switches); n > 0 && depth == switches[n-1].depth && strings.HasPrefix(text, "case ") {
				context = context || switches[n-1].providerContext
				sourceContext = sourceContext || switches[n-1].sourceContext
			}
			depth += strings.Count(code, "{") - strings.Count(code, "}")
			for len(switches) > 0 && depth < switches[len(switches)-1].depth {
				switches = switches[:len(switches)-1]
			}
		}
		if enumName != "" {
			if member := enumMember.FindStringSubmatch(text); member != nil {
				values = append(values, member[1])
			}
		}
		for _, value := range values {
			if m.valueIsProvider(value, context, sourceContext) {
				hits = append(hits, fmt.Sprintf("%s:%d %q", name, i+1, value))
			}
		}
	}
	return hits
}

func quotedValues(text string) []string {
	var values []string
	for _, groups := range quotedText.FindAllStringSubmatch(text, -1) {
		for _, value := range groups[1:] {
			if value != "" {
				values = append(values, value)
				break
			}
		}
	}
	return values
}

func isYAML(name string) bool { return path.Ext(name) == ".yml" || path.Ext(name) == ".yaml" }

// scanYAML reads every key and value of a data file of the app, quoted or not.
func (m matcher) scanYAML(name string, data []byte) ([]string, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var hits []string
	var walk func(node *yaml.Node)
	walk = func(node *yaml.Node) {
		if node.Kind == yaml.ScalarNode && m.valueIsProvider(node.Value, false, false) {
			hits = append(hits, fmt.Sprintf("%s:%d %q", name, node.Line, node.Value))
		}
		for _, child := range node.Content {
			walk(child)
		}
	}
	walk(&document)
	return hits, nil
}

func scannedFile(name string, deployment bool) bool {
	ext := path.Ext(name)
	switch ext {
	case ".go", ".json", ".tsp", ".ts", ".tsx":
	default:
		if !deployment && !strings.HasPrefix(name, "config/") && (!isYAML(name) || !strings.HasPrefix(name, "internal/")) {
			return false
		}
	}
	if ext == ".json" && !deployment && !strings.HasPrefix(name, "config/") &&
		!strings.HasPrefix(name, "locales/") && !strings.HasPrefix(name, "internal/kernel/i18n/locales/") &&
		name != docsRegistry {
		return false
	}
	return true
}
