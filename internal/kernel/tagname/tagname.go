// Package tagname says when two Tag names are one Tag: around its trimmed text, in Unicode
// canonical form (NFC) and with its case folded in full, so "VIP" and "vip" are one Tag, as are
// "Café" written with one code point or with a combining accent, and "Straße" and "STRASSE"
// (GLOSSARY). The Tag keeps the name as first written; every comparison of a name goes through Key:
// the stored key (tags.name_key, unique in a Workspace), a lookup by name, and a definition (a
// Condition, a step, an Action) naming a Tag. Postgres never computes it, so the database and the
// code cannot fold a name differently.
package tagname

import (
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// Key is the form a Tag name is matched in: the trimmed name in NFC, case-folded, in NFC again
// (folding can leave a string denormalized). A cases.Caser keeps state and is not safe for
// concurrent use, so each call makes its own.
func Key(name string) string {
	folded := cases.Fold().String(norm.NFC.String(strings.TrimSpace(name)))
	return norm.NFC.String(folded)
}

// Same reports whether two names are one Tag's.
func Same(a, b string) bool { return Key(a) == Key(b) }
