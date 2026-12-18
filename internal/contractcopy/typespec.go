package contractcopy

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// CheckTypeSpec is rule 6 inside the contract itself: a TypeSpec enum that lists every member of
// another enum (the same names and, where a value is explicit, the same values) repeats it, and
// `...Other` belongs there. The generated OpenAPI cannot tell a spread from a copy, so the
// declarations are read from typespec/**/*.tsp. The compiler is Node's and this tool is Go: a
// declaration is read by a small scanner (comments stripped, `enum Name { … }` bodies split at
// top-level commas, decorators dropped), which is all the enum grammar needs. An enum that
// spreads the one it is compared with is not a copy of it, whichever way the spread runs.
//
// Fewer than minCopied members is no copy: the closed pairs and triples (active and inactive, the
// sending channels) are the vocabularies of their own contracts that happen to agree today.
func CheckTypeSpec(root string) ([]string, error) {
	var enums []tspEnum
	err := filepath.WalkDir(filepath.Join(root, "typespec"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".tsp" {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		enums = append(enums, parseEnums(filepath.ToSlash(rel), string(raw))...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	byName := map[string]*tspEnum{}
	for i := range enums {
		if byName[enums[i].name] == nil {
			byName[enums[i].name] = &enums[i]
		}
	}
	var out []string
	for i := range enums {
		a := &enums[i]
		own := map[string]bool{}
		for _, m := range a.members {
			own[m] = true
		}
		for j := range enums {
			b := &enums[j]
			if i == j || b.name == a.name {
				continue
			}
			all := byName[b.name].resolve(byName, nil)
			if len(all) < minCopied || !isSubset(all, own) || slices.Contains(b.resolveNames(byName, nil), a.name) {
				continue
			}
			// Of two enums with the same members the later one is the copy.
			if len(all) == len(own) && j > i {
				continue
			}
			out = append(out, fmt.Sprintf("%s:%d: rule 6: enum %s repeats every member of %s; fix: spread it (...%s)",
				a.file, a.line, a.name, b.name, b.name))
			break
		}
	}
	return out, nil
}

const minCopied = 4

func isSubset(sub []string, set map[string]bool) bool {
	return !slices.ContainsFunc(sub, func(m string) bool { return !set[m] })
}

// tspEnum is one declaration: its own members as "name=value" keys (an implicit value is the
// name, quoted) and the enums it spreads.
type tspEnum struct {
	name    string
	file    string
	line    int
	members []string
	spreads []string
}

// resolveNames is the name of e and of every enum it spreads, transitively.
func (e *tspEnum) resolveNames(byName map[string]*tspEnum, seen map[string]bool) []string {
	if seen == nil {
		seen = map[string]bool{}
	}
	if seen[e.name] {
		return nil
	}
	seen[e.name] = true
	out := []string{e.name}
	for _, s := range e.spreads {
		if o := byName[s]; o != nil {
			out = append(out, o.resolveNames(byName, seen)...)
		}
	}
	return out
}

// resolve is every member of e, the spread enums' included.
func (e *tspEnum) resolve(byName map[string]*tspEnum, seen map[string]bool) []string {
	if seen == nil {
		seen = map[string]bool{}
	}
	if seen[e.name] {
		return nil
	}
	seen[e.name] = true
	out := slices.Clone(e.members)
	for _, s := range e.spreads {
		if o := byName[s]; o != nil {
			out = append(out, o.resolve(byName, seen)...)
		}
	}
	return out
}

var enumHead = regexp.MustCompile(`\benum\s+([A-Za-z_]\w*)\s*\{`)

// parseEnums reads every enum declaration of one TypeSpec file.
func parseEnums(file, src string) []tspEnum {
	src = blankComments(src)
	var out []tspEnum
	for _, m := range enumHead.FindAllStringSubmatchIndex(src, -1) {
		body, ok := braceBody(src, m[1])
		if !ok {
			continue
		}
		e := tspEnum{name: src[m[2]:m[3]], file: file, line: 1 + strings.Count(src[:m[0]], "\n")}
		for _, item := range splitTop(body) {
			item = strings.TrimSpace(dropDecorators(item))
			switch {
			case item == "":
			case strings.HasPrefix(item, "..."):
				ref := strings.TrimSpace(item[3:])
				e.spreads = append(e.spreads, ref[strings.LastIndex(ref, ".")+1:])
			default:
				name, value, explicit := strings.Cut(item, ":")
				name = strings.Trim(strings.TrimSpace(name), "`")
				value = strings.TrimSpace(value)
				if !explicit {
					value = `"` + name + `"`
				}
				e.members = append(e.members, name+"="+value)
			}
		}
		out = append(out, e)
	}
	return out
}

// blankComments replaces every comment with spaces (newlines stay, so lines still count) and
// leaves string literals alone.
func blankComments(s string) string {
	b := []byte(s)
	for i := 0; i < len(b); {
		switch {
		case b[i] == '"':
			for i++; i < len(b) && b[i] != '"' && b[i] != '\n'; i++ {
				if b[i] == '\\' {
					i++
				}
			}
			i++
		case b[i] == '/' && i+1 < len(b) && b[i+1] == '/':
			for ; i < len(b) && b[i] != '\n'; i++ {
				b[i] = ' '
			}
		case b[i] == '/' && i+1 < len(b) && b[i+1] == '*':
			for ; i < len(b) && (b[i] != '*' || i+1 >= len(b) || b[i+1] != '/'); i++ {
				if b[i] != '\n' {
					b[i] = ' '
				}
			}
			for k := 0; k < 2 && i < len(b); k, i = k+1, i+1 {
				b[i] = ' '
			}
		default:
			i++
		}
	}
	return string(b)
}

// braceBody is the text between the `{` before from and its match.
func braceBody(s string, from int) (string, bool) {
	depth := 1
	for i := from; i < len(s); i++ {
		switch s[i] {
		case '"':
			i = skipString(s, i)
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[from:i], true
			}
		}
	}
	return "", false
}

func skipString(s string, i int) int {
	for i++; i < len(s) && s[i] != '"'; i++ {
		if s[i] == '\\' {
			i++
		}
	}
	return i
}

// splitTop splits at the commas that sit outside brackets and strings.
func splitTop(s string) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			i = skipString(s, i)
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	return append(out, s[start:])
}

// dropDecorators removes the leading `@name` and `@name(…)` of a member.
func dropDecorators(s string) string {
	for {
		s = strings.TrimSpace(s)
		if !strings.HasPrefix(s, "@") {
			return s
		}
		i := 1
		for i < len(s) && (s[i] == '_' || s[i] == '.' || s[i] >= '0' && s[i] <= '9' || s[i] >= 'A' && s[i] <= 'Z' || s[i] >= 'a' && s[i] <= 'z') {
			i++
		}
		rest := strings.TrimSpace(s[i:])
		if strings.HasPrefix(rest, "(") {
			depth := 0
			for k := 0; k < len(rest); k++ {
				switch rest[k] {
				case '"':
					k = skipString(rest, k)
				case '(':
					depth++
				case ')':
					depth--
					if depth == 0 {
						rest = rest[k+1:]
						k = len(rest)
					}
				}
			}
		}
		s = rest
	}
}
