package schema

import (
	"strconv"

	"entgo.io/ent/dialect"
)

// varchar is the column type of a text capped at n characters, so the database refuses a longer
// one than MaxLen(n) lets ent write.
func varchar(n int) map[string]string {
	return map[string]string{dialect.Postgres: "varchar(" + strconv.Itoa(n) + ")"}
}
