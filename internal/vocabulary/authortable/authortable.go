// Package authortable names what an author table's unique index of unapproved rows is called and
// holds (ADR 0132). ent/schema builds the index from these, the scoped client's upsert targets its
// predicate, and each author table's owner declares the index a fault (ADR 0106) from them, so none
// of them reads the schema.
package authortable

import (
	"regexp"
	"strings"
)

var camelBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)

// Table is the name of an authored entity's table, and so of the edge to its author table: the
// entity's name in snake_case, as ent names it.
func Table(object string) string {
	return strings.ToLower(camelBoundary.ReplaceAllString(object, "${1}_${2}"))
}

// ObjectColumn is the column of an author table that holds the id of the authored entity.
func ObjectColumn(object string) string { return Table(object) + "_id" }

// UnapprovedIndex names the unique index of an author table's unapproved rows, one per distinct
// author, which counts its NULLs as one value (NULLS NOT DISTINCT).
func UnapprovedIndex(object string) string { return Table(object) + "_authors_unapproved" }

// UnapprovedFault is why no client can break that index, as each author table's owner declares it
// a fault (ADR 0106): the scoped client records an author with ON CONFLICT on it.
const UnapprovedFault = "the scoped client records an author with ON CONFLICT on it: a later write of the same author moves its row"

// UnapprovedWhere is the predicate of that index: an unapproved row whose User and token, each that
// it names, still exist. A row whose User was deleted or whose token went keeps its snapshot names
// and leaves the index, so two authors whose references were set null never collide on it; no write
// upserts such a row again, since its User or token can no longer write.
const UnapprovedWhere = "approved_at IS NULL" +
	" AND (user_id IS NOT NULL OR user_name IS NULL)" +
	" AND (token_id IS NOT NULL OR token_name IS NULL)"
