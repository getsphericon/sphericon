package contractcopy

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// ImageRule is the ast-grep rule of rule 20 (ADR 0132): a `src` or `srcSet` that reads a field it
// names is refused, so an image whose URL someone outside the Workspace wrote loads only after a
// Member clicks. Its names are a copy of what the contract says, so CheckImages holds them to it.
const ImageRule = "ast-grep/rules/remote-image-loads-on-click.yml"

// ConsoleSpecs are the contracts whose resources the frontend renders: the app's and the Staff
// console's, with the Edition's sections of it.
var ConsoleSpecs = []string{"openapi/site.openapi.json", "openapi/staff.openapi.json", "ee/openapi/staffee.openapi.json"}

// imageName is a field name that says it holds an image's URL.
var imageName = regexp.MustCompile(`(?i)image|avatar|logo|photo|icon`)

// imageURLRef is the contract's scalar of an image's https URL.
const imageURLRef = "#/components/schemas/ImageUrl"

// CheckImages reports every untrusted image field of specs, the contracts the console renders, that the
// click-to-load rule does not account for. An image field is a property the contract marks
// x-untrusted whose schema is the ImageUrl scalar or whose name names an image. The rule accounts
// for it when every list of names it matches against holds the field's name, or when its
// metadata.memberWritten names the field (`<Schema>.<field>`): ADR 0132 holds back only what a
// non-Member wrote.
func CheckImages(root string, specs []string) ([]string, error) {
	rule, err := readImageRule(filepath.Join(root, ImageRule))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, spec := range specs {
		fields, err := untrustedImages(filepath.Join(root, spec))
		if err != nil {
			return nil, err
		}
		for _, f := range fields {
			if rule.memberWritten[f.schema+"."+f.name] || rule.holds(f.name) {
				continue
			}
			out = append(out, fmt.Sprintf("%s: %s.%s: rule 20: an untrusted image URL %s does not hold back; "+
				"fix: add %q to each list of names of the rule, or name %s.%s in its metadata.memberWritten when only a Member writes it",
				spec, f.schema, f.name, ImageRule, f.name, f.schema, f.name))
		}
	}
	return out, nil
}

// imageRule is what CheckImages reads of the rule: the lists of names it matches (one per
// pattern, each a `^(a|b)$` regex) and the fields it names Member-written.
type imageRule struct {
	names         [][]string
	memberWritten map[string]bool
}

func (r imageRule) holds(name string) bool {
	return len(r.names) > 0 && !slices.ContainsFunc(r.names, func(list []string) bool { return !slices.Contains(list, name) })
}

var namesRegex = regexp.MustCompile(`^\^\(?([A-Za-z0-9_|]+)\)?\$$`)

func readImageRule(path string) (imageRule, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return imageRule{}, err
	}
	var doc struct {
		Metadata struct {
			MemberWritten []string `yaml:"memberWritten"`
		} `yaml:"metadata"`
		Rule any `yaml:"rule"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return imageRule{}, fmt.Errorf("%s: %w", path, err)
	}
	r := imageRule{memberWritten: map[string]bool{}}
	for _, f := range doc.Metadata.MemberWritten {
		r.memberWritten[f] = true
	}
	var walk func(node any)
	walk = func(node any) {
		switch n := node.(type) {
		case map[string]any:
			if kind, _ := n["kind"].(string); kind == "identifier" || kind == "property_identifier" {
				if m := namesRegex.FindStringSubmatch(fmt.Sprint(n["regex"])); len(m) == 2 && !isAttribute(m[1]) {
					r.names = append(r.names, strings.Split(m[1], "|"))
				}
			}
			for _, k := range slices.Sorted(maps.Keys(n)) {
				walk(n[k])
			}
		case []any:
			for _, v := range n {
				walk(v)
			}
		}
	}
	walk(doc.Rule)
	if len(r.names) == 0 {
		return r, fmt.Errorf("%s: no list of field names", path)
	}
	return r, nil
}

// isAttribute reports whether the names are the JSX attributes the rule matches (src, srcSet,
// srcDoc), not the fields they read.
func isAttribute(names string) bool {
	return slices.ContainsFunc(strings.Split(names, "|"), func(n string) bool { return strings.HasPrefix(n, "src") })
}

type field struct{ schema, name string }

// untrustedImages lists the untrusted image fields of the OpenAPI document at path, by schema then
// field name.
func untrustedImages(path string) ([]field, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var out []field
	for _, schema := range slices.Sorted(maps.Keys(doc.Components.Schemas)) {
		props := doc.Components.Schemas[schema].Properties
		for _, name := range slices.Sorted(maps.Keys(props)) {
			// A reference that may be null is an anyOf of it and null (ADR 0222).
			type ref struct {
				Ref string `json:"$ref"`
			}
			var p struct {
				Untrusted bool   `json:"x-untrusted"`
				Ref       string `json:"$ref"`
				AnyOf     []ref  `json:"anyOf"`
			}
			if err := json.Unmarshal(props[name], &p); err != nil {
				return nil, fmt.Errorf("%s: %s.%s: %w", path, schema, name, err)
			}
			isImageURL := slices.Contains(append([]ref{{p.Ref}}, p.AnyOf...), ref{imageURLRef})
			if p.Untrusted && (isImageURL || imageName.MatchString(name)) {
				out = append(out, field{schema, name})
			}
		}
	}
	return out, nil
}
