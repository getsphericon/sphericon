// Package scopegen writes the access tables of the API surfaces (ADR 0026, ADR 0061) from what
// the TypeSpec contract declares on each operation of an OpenAPI document, and the Go types of
// the contract's access vocabularies (Permission, API token scope, the scopes a User may give)
// in the packages that read them, with the other contract vocabulary the
// core shares (the System event actions, the problem codes a refusal carries). A Table is one generated Go file; Tables lists every file `tools/scopegen` writes. Every
// operation of a table's document must carry the declaration the table reads, and a missing one,
// or one its row would not enforce, fails generation, so an operation is never open by omission: a
// surface refuses an operation its table has no entry for. `tsp compile` refuses the same
// declarations first (`@everyOperationDeclares`, typespec/lib); these checks are the last guard on
// the document, kept because a row written without them would open the operation.
package scopegen

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"slices"
	"strings"
	"unicode"
)

// externalImport is how a table of the external API imports its generated package.
const externalImport = `externalapi "github.com/getsphericon/sphericon/gen/external"`

// Document is an OpenAPI document as the tables read it: its operations, sorted by id, and the
// raw document for a table that reads more than the operations.
type Document struct {
	Operations []Operation
	Raw        []byte
}

// Operation is one operation of a Document with the extensions it declares.
type Operation struct {
	ID     string
	Method string
	Path   string
	// Deprecated is whether the contract marks the operation `deprecated` (`#deprecated`).
	Deprecated bool
	// Extensions are the operation's `x-` members, undecoded.
	Extensions map[string]json.RawMessage
	// Parameters are the operation's own parameters, as the document names them: the member `name` of
	// an inline one, the last element of the `$ref` of one the document shares.
	Parameters []string
	// Public is whether the operation declares no security requirement of its own (`security: [{}]`).
	Public bool
	// Tokenless is whether the operation declares security and none of its requirements is the
	// Bearer token: it takes no API token, either because it is public or because it presents a
	// credential of its own (the first token's bootstrap token).
	Tokenless bool
}

// Name is ogen's name of the operation: `ServiceHolds_set` is `ServiceHoldsSet`, and
// `Automations_dryRunHttpStep` is `AutomationsDryRunHTTPStep` (ogen.yml's naming/camel_initialisms).
func (o Operation) Name() string {
	return OgenName(o.ID)
}

// ogenInitialisms is ogen's list of initialisms (ogen's internal/naming, which no other module
// may import), as of the ogen go.mod pins. A name it forms differently after an upgrade fails the
// build: every table keys an operation by ogen's constant.
var ogenInitialisms = func() map[string]string {
	m := map[string]string{}
	for _, v := range []string{
		"ACL", "API", "ASCII", "AWS", "CPU", "CSS", "DNS", "EOF", "GB", "GUID",
		"HTML", "HTTP", "HTTPS", "ID", "IP", "JSON", "KB", "LHS", "MAC", "MB",
		"QPS", "RAM", "RHS", "RPC", "SLA", "SMTP", "SQL", "SSH", "SSO", "TLS",
		"TTL", "UI", "UID", "URI", "URL", "UTF8", "UUID", "VM", "XML", "XMPP",
		"XSRF", "XSS", "SMS", "CDN", "TCP", "UDP", "DC", "PFS", "P2P",
		"SHA256", "SHA1", "MD5", "SRP", "2FA", "OAuth", "OAuth2",
		"PNG", "JPG", "GIF", "MP4", "WEBP",
	} {
		m[strings.ToLower(v)] = v
	}
	return m
}()

// OgenName is the Go name ogen gives the identifier s with naming/camel_initialisms: s splits at
// every rune that is not a letter or a digit and where a lower-case rune meets an upper-case one
// (a run of upper-case runes stays one part); each part is upper-cased first, or written as its
// initialism.
func OgenName(s string) string {
	var parts []string
	var part []rune
	push := func() {
		if len(part) == 0 {
			return
		}
		word := string(part)
		if v, ok := ogenInitialisms[strings.ToLower(word)]; ok {
			word = v
		}
		parts = append(parts, word)
		part = nil
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			push()
			continue
		}
		if len(part) > 0 && unicode.IsUpper(r) && !unicode.IsUpper(part[len(part)-1]) {
			push()
		}
		if len(part) == 0 {
			r = unicode.ToUpper(r)
		}
		part = append(part, r)
	}
	push()
	return strings.Join(parts, "")
}

// String names the operation in a generation error: its method, path and id.
func (o Operation) String() string {
	return fmt.Sprintf("%s %s (%s)", strings.ToUpper(o.Method), o.Path, o.ID)
}

// HasPathParam reports whether the operation's path template has the parameter name.
func (o Operation) HasPathParam(name string) bool {
	return strings.Contains(o.Path, "{"+name+"}")
}

// Strings is the list of strings the operation declares under the extension ext, and whether it
// declares it at all (an empty list is a declaration).
func (o Operation) Strings(ext string) (vals []string, declared bool, err error) {
	raw, ok := o.Extensions[ext]
	if !ok {
		return nil, false, nil
	}
	if err := json.Unmarshal(raw, &vals); err != nil {
		return nil, true, fmt.Errorf("%s: %s is not a list of strings: %w", o, ext, err)
	}
	return vals, true, nil
}

// Text is the string the operation declares under the extension ext, "" when it declares none.
func (o Operation) Text(ext string) (string, error) {
	raw, ok := o.Extensions[ext]
	if !ok {
		return "", nil
	}
	var v string
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", fmt.Errorf("%s: %s is not a string: %w", o, ext, err)
	}
	return v, nil
}

// Flag is whether the operation carries the mark ext. A mark is true or absent: false says
// nothing an absent mark does not, so it is refused like a value that is not a boolean.
func (o Operation) Flag(ext string) (bool, error) {
	raw, ok := o.Extensions[ext]
	if !ok {
		return false, nil
	}
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return false, fmt.Errorf("%s: %s is not a boolean: %w", o, ext, err)
	}
	if !v {
		return false, fmt.Errorf("%s declares %s false: leave the mark out instead", o, ext)
	}
	return true, nil
}

// Table is one generated Go file: a composite literal named by Var whose entries Rows derives from
// the Document at Spec, or the declarations Decls renders. Paths are relative to the repository
// root, where `mise run generate` runs.
type Table struct {
	// Spec is the OpenAPI document read, Out the Go file written.
	Spec, Out string
	// Package is the package clause of Out; Imports are its import specs (`alias "path"`).
	Package string
	Imports []string
	// Doc is the comment over the map, without the comment markers, one line per element.
	Doc []string
	// Var is the map's name, Type its type (`map[K]V`).
	Var, Type string
	// Rows are the literal's entries, each `key: value` for a map. An error fails generation.
	Rows func(Document) ([]string, error)
	// Decls, when set, renders the file's declarations in place of the Var literal: for a file
	// that declares a type of its own (EnumType). An error fails generation.
	Decls func(Document) (string, error)
}

// PerOperation is the Rows of a table with one entry per operation: row renders it.
func PerOperation(row func(Operation) (string, error)) func(Document) ([]string, error) {
	return func(doc Document) ([]string, error) {
		rows := make([]string, 0, len(doc.Operations))
		for _, op := range doc.Operations {
			r, err := row(op)
			if err != nil {
				return nil, err
			}
			rows = append(rows, r)
		}
		return rows, nil
	}
}

// The OpenAPI documents the tables read.
const (
	coreSpec     = "tmp/core.openapi.json"
	siteSpec     = "openapi/site.openapi.json"
	externalSpec = "openapi/external.openapi.json"
)

// Tables are the files `tools/scopegen` writes: the core's. An Edition writes those of its own
// contracts with Write.
var Tables = []Table{
	ExternalScopes, ExternalOrganizationScopes, ExternalPermissions, SitePermissions, GrantPermissions,
	Permissions, StaffPermissions, TokenScopes, OrganizationTokenScopes, UserScopes, SystemEventActions, SystemEventCatalogue, SystemEventProperties, ReservedActionPrefixes, InstanceActivityActions, WebhookOperationalActions, AuditActions, ProblemCodes, ProblemStatuses, CollectStatuses, APIVersions, ConditionCombinators, ConditionAttributes, ConditionLineKeys, ConditionOperators,
	AutomationWarnings, FormObservations, OnsiteFormRules, TrackingOutcomes, AttentionReportKinds, AttentionWebhookKinds, ChangeSourceKinds, ErasureKinds, OperationEffects, Weekdays, DateRecurrences, DateFieldKinds, WaitUntilForms, AwaitsKinds,
	ConditionKinds, SiteRateLimits, ExternalDeprecations, ExternalIdempotent,
	StaffRateLimits, StaffPermissionsMap, SiteLinks, APILinks,
	sendingWebhookData, contactWebhookData, orchestrationWebhookData,
}

// Write writes the Go file of every table, reading and parsing each document once.
func Write(tables []Table) error {
	docs := map[string]Document{}
	for i := range tables {
		t := &tables[i]
		doc, ok := docs[t.Spec]
		if !ok {
			spec, err := os.ReadFile(t.Spec)
			if err != nil {
				return err
			}
			if doc, err = t.parse(spec); err != nil {
				return err
			}
			docs[t.Spec] = doc
		}
		src, err := t.render(doc)
		if err != nil {
			return err
		}
		if err := os.WriteFile(t.Out, src, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// Generate renders the table's Go source for an OpenAPI document.
func (t Table) Generate(spec []byte) ([]byte, error) {
	doc, err := t.parse(spec)
	if err != nil {
		return nil, err
	}
	return t.render(doc)
}

// parse reads the table's document.
func (t Table) parse(spec []byte) (Document, error) {
	doc, err := Parse(spec)
	if err != nil {
		return Document{}, fmt.Errorf("scopegen: %s: %w", t.Spec, err)
	}
	return doc, nil
}

// render renders the table's Go source for its parsed document.
func (t Table) render(doc Document) ([]byte, error) {
	body, err := t.body(doc)
	if err != nil {
		return nil, fmt.Errorf("scopegen: %s: %w", t.Spec, err)
	}

	var b bytes.Buffer
	fmt.Fprintf(&b, "// Code generated by tools/scopegen from %s. DO NOT EDIT.\n\npackage %s\n\n", t.Spec, t.Package)
	switch len(t.Imports) {
	case 0:
	case 1:
		fmt.Fprintf(&b, "import %s\n\n", t.Imports[0])
	default:
		b.WriteString("import (\n")
		for _, imp := range t.Imports {
			fmt.Fprintf(&b, "\t%s\n", imp)
		}
		b.WriteString(")\n\n")
	}
	b.WriteString(body)
	return format.Source(b.Bytes())
}

// body renders the declarations of the file: Decls, or the Var literal of the sorted Rows.
func (t Table) body(doc Document) (string, error) {
	if t.Decls != nil {
		return t.Decls(doc)
	}
	rows, err := t.Rows(doc)
	if err != nil {
		return "", err
	}
	slices.Sort(rows)
	var b strings.Builder
	writeLiteral(&b, t.Doc, t.Var, t.Type, rows)
	return b.String(), nil
}

// writeLiteral writes the declaration of the variable name as the composite literal of type typ
// with the entries, under the comment doc.
func writeLiteral(b *strings.Builder, doc []string, name, typ string, entries []string) {
	writeDoc(b, doc)
	fmt.Fprintf(b, "var %s = %s{\n", name, typ)
	for _, e := range entries {
		fmt.Fprintf(b, "\t%s,\n", e)
	}
	b.WriteString("}\n")
}

// writeDoc writes the lines as a comment.
func writeDoc(b *strings.Builder, lines []string) {
	for _, line := range lines {
		fmt.Fprintf(b, "// %s\n", line)
	}
}

// componentSchemas are the component schemas of an OpenAPI document by name, each decoded as S.
func componentSchemas[S any](raw []byte) (map[string]S, error) {
	var doc struct {
		Components struct {
			Schemas map[string]S `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	return doc.Components.Schemas, nil
}

// Parse reads the operations of an OpenAPI document.
func Parse(spec []byte) (Document, error) {
	var raw struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(spec, &raw); err != nil {
		return Document{}, err
	}
	doc := Document{Raw: spec}
	for path, item := range raw.Paths {
		for method, body := range item {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(body, &fields); err != nil {
				continue // a path-level member that is not an operation (parameters, $ref)
			}
			var id string
			if err := json.Unmarshal(fields["operationId"], &id); err != nil || id == "" {
				continue
			}
			op := Operation{ID: id, Method: method, Path: path, Extensions: map[string]json.RawMessage{}}
			if raw, ok := fields["deprecated"]; ok {
				if err := json.Unmarshal(raw, &op.Deprecated); err != nil {
					return Document{}, fmt.Errorf("%s: deprecated is not a boolean: %w", op, err)
				}
			}
			if err := readAccess(&op, fields); err != nil {
				return Document{}, err
			}
			for k, v := range fields {
				if strings.HasPrefix(k, "x-") {
					op.Extensions[k] = v
				}
			}
			doc.Operations = append(doc.Operations, op)
		}
	}
	slices.SortFunc(doc.Operations, func(a, b Operation) int { return strings.Compare(a.ID, b.ID) })
	return doc, nil
}

// readAccess reads the operation's own parameters and whether it declares no security requirement
// from the members of the operation.
func readAccess(o *Operation, fields map[string]json.RawMessage) error {
	var params []struct {
		Name string `json:"name"`
		Ref  string `json:"$ref"`
	}
	if raw, ok := fields["parameters"]; ok {
		if err := json.Unmarshal(raw, &params); err != nil {
			return fmt.Errorf("%s: parameters: %w", o, err)
		}
	}
	for _, p := range params {
		o.Parameters = append(o.Parameters, cmp.Or(p.Name, p.Ref[strings.LastIndex(p.Ref, "/")+1:]))
	}
	if raw, ok := fields["security"]; ok {
		var requirements []map[string]json.RawMessage
		if err := json.Unmarshal(raw, &requirements); err != nil {
			return fmt.Errorf("%s: security: %w", o, err)
		}
		o.Public = len(requirements) > 0 && !slices.ContainsFunc(requirements, func(r map[string]json.RawMessage) bool { return len(r) > 0 })
		o.Tokenless = len(requirements) > 0 && !slices.ContainsFunc(requirements, func(r map[string]json.RawMessage) bool {
			_, bearer := r["BearerAuth"]
			return bearer
		})
	}
	return nil
}

// Pascal upper-cases the first letter of each part split at separators and keeps the rest:
// `sending_domains:manage` is `SendingDomainsManage`.
func Pascal(s string, sep func(rune) bool) string {
	var b strings.Builder
	for part := range strings.FieldsFuncSeq(s, sep) {
		r := []rune(part)
		b.WriteRune(unicode.ToUpper(r[0]))
		b.WriteString(string(r[1:]))
	}
	return b.String()
}

// valueName is the Go name of an enum value written `resource:verb` (a scope, a Permission) or
// `resource.verb` (a System event's action).
func valueName(v string) string {
	return Pascal(v, func(r rune) bool { return r == ':' || r == '.' || r == '_' })
}

// Names renders values as a Go slice literal of the identifiers prefix+valueName, or nil.
func Names(prefix string, values []string) string {
	if len(values) == 0 {
		return "nil"
	}
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = prefix + valueName(v)
	}
	return "{" + strings.Join(out, ", ") + "}"
}
