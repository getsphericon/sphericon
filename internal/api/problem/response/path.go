package response

import (
	"encoding/json/jsontext"
	"strconv"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// FieldFailure records the path and reason a request field was refused.
type FieldFailure struct {
	Path   Path
	Code   validation.Code
	Detail string
}

// Path locates a field through object keys and array indexes.
type Path []step

// Pointer is the JSON Pointer of the body field at path: each key and each index a segment,
// "~" and "/" in a key escaped as "~0" and "~1".
func (path Path) Pointer() string {
	var p jsontext.Pointer
	for _, s := range path {
		if s.item {
			p = p.AppendToken(strconv.Itoa(s.index))
			continue
		}
		p = p.AppendToken(s.key)
	}
	return string(p)
}

// namePath is the path of the field a module's refusal names the way a form does (ADR 0206):
// the keys joined by dots and an index in brackets (`entries[1].name`), which `validation.Nested`
// and `validation.Index` make. "" names no field.
func namePath(name string) Path {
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
	return path
}

// FormName gives the frontend field name, retaining array indexes.
func (path Path) FormName() string {
	var name strings.Builder
	for _, s := range path {
		if s.item {
			name.WriteByte('[')
			name.WriteString(strconv.Itoa(s.index))
			name.WriteByte(']')
			continue
		}
		if name.Len() > 0 {
			name.WriteByte('.')
		}
		name.WriteString(s.key)
	}
	return name.String()
}
