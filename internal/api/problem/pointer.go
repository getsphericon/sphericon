package problem

import (
	"strconv"
	"strings"

	"github.com/samber/lo"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// fieldFailure is one entry of a problem's `errors`: the JSON Pointer (RFC 6901) of the request
// body field, why it is refused (a code of the catalog) and the words for a person.
type fieldFailure struct {
	pointer string
	code    validation.Code
	detail  string
}

// fieldProblems is failures as the contract's list.
func fieldProblems(failures []fieldFailure) []siteapi.FieldProblem {
	return lo.Map(failures, func(f fieldFailure, _ int) siteapi.FieldProblem {
		return siteapi.FieldProblem{Pointer: f.pointer, Code: mapper.Code(f.code), Detail: f.detail}
	})
}

// pointerOf is the JSON Pointer of the body field at path: each key and each index a segment,
// "~" and "/" in a key escaped as "~0" and "~1".
func pointerOf(path []step) string {
	var b strings.Builder
	for _, s := range path {
		b.WriteByte('/')
		if s.item {
			b.WriteString(strconv.Itoa(s.index))
			continue
		}
		b.WriteString(strings.NewReplacer("~", "~0", "/", "~1").Replace(s.key))
	}
	return b.String()
}

// namePointer is the pointer of the field a module's refusal names the way a form does (ADR 0206):
// the keys joined by dots and an index in brackets (`entries[1].name`), which `validation.Nested`
// and `validation.Index` make. "" names no field.
func namePointer(name string) string {
	var path []step
	for part := range strings.SplitSeq(name, ".") {
		key, indexes, _ := strings.Cut(part, "[")
		if key != "" {
			path = append(path, step{key: key})
		}
		for index := range strings.SplitSeq(strings.TrimSuffix(indexes, "]"), "][") {
			if i, err := strconv.Atoi(index); err == nil {
				path = append(path, step{index: i, item: true})
			}
		}
	}
	return pointerOf(path)
}
