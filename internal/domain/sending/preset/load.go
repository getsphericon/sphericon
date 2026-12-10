package preset

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"path"
	"slices"
	"strconv"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v4"
)

// Schema is the JSON Schema of the Preset file (draft 2020-12), published for editors
// (`# yaml-language-server: $schema=...`) and the validator the loader uses.
//
//go:embed preset.schema.json
var Schema []byte

//go:embed builtin/*.yaml
var builtinFS embed.FS

const fileSchemaURL = "https://sphericon.app/schemas/preset-1.schema.json"

// file is the decoded Preset file.
type file struct {
	Version     int            `json:"version"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Params      map[string]any `json:"params"`
	Verify      verifyConfig   `json:"verify"`
	Transform   string         `json:"transform"`
	Reports     reportsDecl    `json:"reports"`
	Tests       []testCase     `json:"tests"`
}

// reportsDecl is a Preset's `reports`: a fixed list of kinds, or the name of a param of the Preset
// through which the source declares complaints and deliveries (ADR 0232). Bounces are always
// reported, so the param form lists no kind but them.
type reportsDecl struct {
	Kinds []Kind
	Param string
}

func (r *reportsDecl) UnmarshalJSON(data []byte) error {
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		var ref struct {
			Param string `json:"param"`
		}
		if err := json.Unmarshal(data, &ref); err != nil {
			return err
		}
		*r = reportsDecl{Kinds: []Kind{Bounce}, Param: ref.Param}
		return nil
	}
	return json.Unmarshal(data, &r.Kinds)
}

type testCase struct {
	Name    string         `json:"name"`
	Now     string         `json:"now"`
	Params  map[string]any `json:"params"`
	Request struct {
		URL     string            `json:"url"`
		Headers map[string]string `json:"headers"`
		Body    string            `json:"body"`
	} `json:"request"`
	Expect struct {
		Notices             *[]DeliveryNotice     `json:"notices"`
		InboundMessages     *[]InboundMessage     `json:"inbound_messages"`
		ReachabilityChanges *[]ReachabilityChange `json:"reachability_changes"`
		Action              *struct {
			Kind ActionKind `json:"kind"`
			URL  string     `json:"url"`
		} `json:"action"`
		Refused string `json:"refused"`
	} `json:"expect"`
}

// Parse reads one Preset file: it must be YAML, valid against the published Preset
// JSON Schema, carry a params schema that compiles, a verify block that is coherent
// and a transform that compiles. An error names the file and the line.
func Parse(name string, data []byte) (*Preset, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, parseError(name, yamlErrorLine(err), err.Error())
	}
	if root.Kind == 0 || len(root.Content) == 0 {
		return nil, parseError(name, 1, "the file is empty")
	}
	var generic any
	if err := root.Content[0].Decode(&generic); err != nil {
		return nil, parseError(name, root.Content[0].Line, err.Error())
	}
	raw, err := json.Marshal(generic)
	if err != nil {
		return nil, parseError(name, root.Content[0].Line, err.Error())
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return nil, parseError(name, 1, err.Error())
	}
	if err := fileSchema.Validate(doc); err != nil {
		line := 1
		if ve, ok := errors.AsType[*jsonschema.ValidationError](err); ok {
			line = lineOf(root.Content[0], deepest(ve))
		}
		return nil, parseError(name, line, err.Error())
	}

	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, parseError(name, 1, err.Error())
	}
	at := func(keys ...string) int { return lineOf(root.Content[0], keys) }

	paramsDoc, err := compileParams(f.Params)
	if err != nil {
		return nil, parseError(name, at("params"), err.Error())
	}
	v, err := newVerifier(f.Verify)
	if err != nil {
		return nil, parseError(name, at("verify"), err.Error())
	}
	code, err := compileTransform(f.Transform)
	if err != nil {
		return nil, parseError(name, at("transform"), err.Error())
	}
	for i := range f.Tests {
		now := f.Tests[i].Now
		if now == "" {
			continue
		}
		if _, err := time.Parse(time.RFC3339, now); err != nil {
			return nil, parseError(name, at("tests", strconv.Itoa(i), "now"), "now is not an RFC 3339 time")
		}
	}
	if err := f.validateReports(); err != nil {
		return nil, parseError(name, at("reports"), err.Error())
	}
	return &Preset{
		name:         f.Name,
		description:  f.Description,
		reports:      f.Reports.Kinds,
		reportsParam: f.Reports.Param,
		params:       f.Params,
		paramsDoc:    paramsDoc,
		verifier:     v,
		transform:    code,
		tests:        f.Tests,
	}, nil
}

func (f *file) validateReports() error {
	allowed, required := f.Reports.Kinds, f.Reports.Kinds
	if f.Reports.Param != "" {
		declarable, err := f.declarable()
		if err != nil {
			return err
		}
		// A source may always carry a delay or a drop: neither is declared nor counted.
		allowed = append([]Kind{Bounce, Delay, Drop}, declarable...)
		required = append([]Kind{Bounce}, declarable...)
	}
	covered := map[Kind]bool{}
	for i := range f.Tests {
		c := &f.Tests[i]
		if c.Expect.Notices == nil {
			continue
		}
		notices := *c.Expect.Notices
		for j := range notices {
			kind := notices[j].Kind
			if !slices.Contains(allowed, kind) {
				return fmt.Errorf("test %q produces undeclared notice kind %q", c.Name, kind)
			}
			covered[kind] = true
		}
	}
	for _, kind := range required {
		if !covered[kind] {
			return fmt.Errorf("no test produces the declared notice kind %q", kind)
		}
	}
	return nil
}

// declarable is the kinds the params schema lets the source declare through the param `reports`
// names: the param must be a list of complaint and delivery.
func (f *file) declarable() ([]Kind, error) {
	name := f.Reports.Param
	props, _ := f.Params["properties"].(map[string]any)
	def, ok := props[name].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("reports names the param %q, which the params do not have", name)
	}
	refusal := fmt.Errorf("the param %q that reports names must be a list whose items are drawn from complaint and delivery", name)
	if def["type"] != "array" {
		return nil, refusal
	}
	items, _ := def["items"].(map[string]any)
	values, _ := items["enum"].([]any)
	if len(values) == 0 {
		return nil, refusal
	}
	var kinds []Kind
	for _, v := range values {
		kind := Kind(fmt.Sprint(v))
		if kind != Complaint && kind != Delivery {
			return nil, refusal
		}
		kinds = append(kinds, kind)
	}
	return kinds, nil
}

func parseError(file string, line int, msg string) error {
	return fmt.Errorf("preset %s:%d: %s", file, line, msg)
}

var fileSchema = mustCompileFileSchema()

func mustCompileFileSchema() *jsonschema.Schema {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(Schema))
	if err != nil {
		panic(fmt.Sprintf("preset: the embedded schema is not JSON: %v", err))
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	if err := c.AddResource(fileSchemaURL, doc); err != nil {
		panic(fmt.Sprintf("preset: the embedded schema: %v", err))
	}
	s, err := c.Compile(fileSchemaURL)
	if err != nil {
		panic(fmt.Sprintf("preset: the embedded schema: %v", err))
	}
	return s
}

func compileParams(params map[string]any) (*jsonschema.Schema, error) {
	doc, err := jsonValue(params)
	if err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	const url = "params.json"
	if err := c.AddResource(url, doc); err != nil {
		return nil, fmt.Errorf("params: %w", err)
	}
	s, err := c.Compile(url)
	if err != nil {
		return nil, fmt.Errorf("params: %w", err)
	}
	return s, nil
}

// deepest is the instance location of the most specific cause of a validation error.
func deepest(ve *jsonschema.ValidationError) []string {
	best := ve.InstanceLocation
	for _, c := range ve.Causes {
		if loc := deepest(c); len(loc) > len(best) || (len(loc) == len(best) && isKind(best) && !isKind(loc)) {
			best = loc
		}
	}
	return best
}

// isKind reports whether a location is the `kind` discriminator of a verify block: a
// `kind` that does not match one oneOf branch is that branch's noise, never the mistake.
func isKind(loc []string) bool { return len(loc) > 0 && loc[len(loc)-1] == "kind" }

// lineOf finds the 1-based line of the node at a path of map keys and sequence
// indexes, or of the deepest node on it that exists.
func lineOf(n *yaml.Node, keys []string) int {
	line := n.Line
	for _, k := range keys {
		var next *yaml.Node
		switch n.Kind {
		case yaml.MappingNode:
			for i := 0; i+1 < len(n.Content); i += 2 {
				if n.Content[i].Value == k {
					next = n.Content[i+1]
					line = n.Content[i].Line
					break
				}
			}
		case yaml.SequenceNode:
			if i, err := strconv.Atoi(k); err == nil && i >= 0 && i < len(n.Content) {
				next = n.Content[i]
				line = next.Line
			}
		}
		if next == nil {
			return line
		}
		n = next
	}
	return line
}

// yamlErrorLine is the line a YAML syntax error marks, or 1 when it marks none.
func yamlErrorLine(err error) int {
	if le, ok := errors.AsType[*yaml.LoadError](err); ok && le.Mark.Line > 0 {
		return le.Mark.Line
	}
	return 1
}

// The built-in Presets the core names in code, each the name of a builtin/<name>.yaml.
const (
	// BuiltinSES reads Amazon SES's notices.
	BuiltinSES = "ses"
	// BuiltinTelegram reads a Telegram bot's updates, the only Preset of a Telegram Integration.
	BuiltinTelegram = "telegram"
	// BuiltinTwilio reads Twilio's status callbacks and inbound texts, the only Preset of a Twilio
	// Integration.
	BuiltinTwilio = "twilio"
)

// Registry holds every Preset of an Instance: the built-in ones and the Self-hoster's.
type Registry struct {
	byName map[string]*Preset
}

// Load parses the built-in Presets and the *.yaml and *.yml files at the root of custom,
// when given. Each Preset must have a unique name and pass its test cases offline.
func Load(custom fs.FS) (*Registry, error) {
	r := &Registry{byName: map[string]*Preset{}}
	sub, err := fs.Sub(builtinFS, "builtin")
	if err != nil {
		return nil, err
	}
	if err := r.add(sub, "built-in "); err != nil {
		return nil, err
	}
	if custom == nil {
		return r, nil
	}
	if err := r.add(custom, ""); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Registry) add(fsys fs.FS, label string) error {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return fmt.Errorf("preset: read directory: %w", err)
	}
	for _, e := range entries {
		ext := path.Ext(e.Name())
		if e.IsDir() || (ext != ".yaml" && ext != ".yml") {
			continue
		}
		data, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			return fmt.Errorf("preset %s%s: %w", label, e.Name(), err)
		}
		p, err := Parse(label+e.Name(), data)
		if err != nil {
			return err
		}
		if _, taken := r.byName[p.name]; taken {
			return fmt.Errorf("preset %s%s: the name %q is already taken by a built-in or another Preset", label, e.Name(), p.name)
		}
		if err := validateCases(context.Background(), p); err != nil {
			return fmt.Errorf("preset %s%s: %w", label, e.Name(), err)
		}
		r.byName[p.name] = p
	}
	return nil
}

// Get returns the Preset of that name.
func (r *Registry) Get(name string) (*Preset, bool) {
	p, ok := r.byName[name]
	return p, ok
}

// Names lists the Presets' names in order.
func (r *Registry) Names() []string {
	return slices.Sorted(maps.Keys(r.byName))
}

// CaseResult is the outcome of one of the Preset's own tests: Err is nil when the case
// passed, and says how it disagreed otherwise.
type CaseResult struct {
	Name string
	Err  error
}

// RunTests runs each case p carries: it posts the case's request with its params and expects the
// facts, or the refusal, it names. A case runs offline, at the clock it names (the Unix epoch when
// it names none) and with the test certificate (TestCertificates).
func (*Engine) RunTests(ctx context.Context, p *Preset) []CaseResult {
	results := make([]CaseResult, 0, len(p.tests))
	for i := range p.tests {
		c := &p.tests[i]
		results = append(results, CaseResult{Name: c.Name, Err: runCase(ctx, p, c)})
	}
	return results
}

// validateCases refuses a Preset at the first failing case on registry load.
func validateCases(ctx context.Context, p *Preset) error {
	for i := range p.tests {
		c := &p.tests[i]
		if err := runCase(ctx, p, c); err != nil {
			return fmt.Errorf("case %q: %w", c.Name, err)
		}
		if c.Expect.Refused == "" && c.Expect.Notices != nil {
			notices := *c.Expect.Notices
			for j := range notices {
				n := &notices[j]
				if (n.Channel == "" || n.Channel == emailChannel) && n.Kind == Delivery {
					p.reportsEmailDelivery = true
				}
			}
		}
	}
	return nil
}

// runCase runs one case of p on an engine of its own: offline, at the case's clock.
func runCase(ctx context.Context, p *Preset, c *testCase) error {
	now := time.Unix(0, 0)
	if c.Now != "" {
		parsed, err := time.Parse(time.RFC3339, c.Now)
		if err != nil {
			return fmt.Errorf("now: %w", err)
		}
		now = parsed
	}
	header := http.Header{}
	for k, v := range c.Request.Headers {
		header.Set(k, v)
	}
	engine := New(NewTestCertificates(), func() time.Time { return now })
	res, err := engine.Handle(ctx, p, HandleInput{
		Request: Request{URL: c.Request.URL, Header: header, Body: []byte(c.Request.Body)}, Params: Params(c.Params),
	})

	if c.Expect.Refused != "" {
		want := map[string]error{
			"unauthentic":      ErrUnauthentic,
			"malformed":        ErrMalformed,
			"transform_failed": ErrTransformFailed,
		}[c.Expect.Refused]
		if !errors.Is(err, want) {
			return fmt.Errorf("expected a refusal %q, got facts %+v and error %w", c.Expect.Refused, res, err)
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("expected facts, got an error: %w", err)
	}
	if err := sameFacts("notices", onEmailUnlessNamed(c.Expect.Notices), res.Notices); err != nil {
		return err
	}
	if err := sameFacts("inbound messages", c.Expect.InboundMessages, res.InboundMessages); err != nil {
		return err
	}
	if err := sameFacts("reachability changes", c.Expect.ReachabilityChanges, res.ReachabilityChanges); err != nil {
		return err
	}
	switch want := c.Expect.Action; {
	case want == nil && res.Action != nil:
		return fmt.Errorf("expected no action, got %s %s", res.Action.Kind, res.Action.URL)
	case want != nil && (res.Action == nil || res.Action.Kind != want.Kind || res.Action.URL != want.URL):
		return fmt.Errorf("expected action %s %s, got %v", want.Kind, want.URL, res.Action)
	}
	return nil
}

// onEmailUnlessNamed is the notices a case expects, each on email unless the case names its
// Channel, as the engine reads a transform's notice.
func onEmailUnlessNamed(want *[]DeliveryNotice) *[]DeliveryNotice {
	if want == nil {
		return nil
	}
	out := slices.Clone(*want)
	for i := range out {
		if out[i].Channel == "" {
			out[i].Channel = emailChannel
		}
	}
	return &out
}

// sameFacts compares the facts of one kind a case expects with those it got; a kind the case
// does not list is expected to be absent.
func sameFacts[F comparable](label string, want *[]F, got []F) error {
	var w []F
	if want != nil {
		w = *want
	}
	if len(w) == 0 && len(got) == 0 {
		return nil
	}
	if !slices.Equal(w, got) {
		return fmt.Errorf("expected %s %+v, got %+v", label, w, got)
	}
	return nil
}
