// Package fieldpath formats the path of a field inside a document ("steps[3]"). It knows no
// catalogue, so the types a table stores may name their parts with it (ADR 0253).
package fieldpath

import "strconv"

// Index is the name of the i-th item of the list field parent, the index in brackets
// ("sendingWindows[0]", ADR 0206).
func Index(parent string, i int) string { return parent + "[" + strconv.Itoa(i) + "]" }
