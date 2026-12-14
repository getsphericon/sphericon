package exportstream_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/insights/exportstream"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// exportedTable is a stream's row type and the table it is read from. Embedded names the child
// rows the row carries inside it (a Contact's Tags): the table, and the column whose key to the
// parent supplies the value the row shows (the Tag, whose name the Contact embeds).
type exportedTable struct {
	row      any
	table    string
	embedded map[string]string
}

// exportedTables is every stream whose rows are a table's, in the order of the stream list.
var exportedTables = []exportedTable{
	{row: exportstream.ContactRow{}, table: "contacts", embedded: map[string]string{"contact_tags": "tag_id"}},
	{row: exportstream.EventRow{}, table: "events"},
	{row: exportstream.MessageRow{}, table: "outbound_messages"},
	{row: exportstream.ErasureRow{}, table: "erasures"},
	{row: exportstream.RemovalRow{}, table: "removals"},
}

// exportedColumns is the columns a row type names: the snake_case of each json key.
func exportedColumns(row any) []string {
	rt := reflect.TypeOf(row)
	columns := make([]string, 0, rt.NumField())
	for field := range rt.Fields() {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		var snake strings.Builder
		for j, r := range name {
			if j > 0 && r >= 'A' && r <= 'Z' {
				snake.WriteByte('_')
			}
			snake.WriteString(strings.ToLower(string(r)))
		}
		columns = append(columns, snake.String())
	}
	return columns
}

// keysNaming is the keys of keys that can change a column among columns: a SET NULL (column) key
// changes its own column only (an owner key keeps the Broadcast of its message, ADR 0250).
func keysNaming(keys []testhelper.ForeignKeyAction, columns ...string) []testhelper.ForeignKeyAction {
	return lo.Filter(keys, func(k testhelper.ForeignKeyAction, _ int) bool {
		return slices.ContainsFunc(k.Changes, func(c string) bool { return slices.Contains(columns, c) })
	})
}

// onDeletes is the action of each key, named by the key.
func onDeletes(keys []testhelper.ForeignKeyAction) map[string]string {
	return lo.SliceToMap(keys, func(k testhelper.ForeignKeyAction) (string, string) { return k.Name, k.OnDelete })
}

// restricted is what the actions of keys must all be: each key named, RESTRICT.
func restricted(keys []testhelper.ForeignKeyAction) map[string]string {
	return lo.SliceToMap(keys, func(k testhelper.ForeignKeyAction) (string, string) { return k.Name, "RESTRICT" })
}

// An exported row changes only by a write of its own (ADR 0246): a foreign key whose child column
// the stream exports, or whose child rows a row embeds, never changes it by SET NULL or CASCADE.
func TestNoForeignKeyChangesAnExportedColumn(t *testing.T) {
	env := testhelper.Setup(t)

	for _, e := range exportedTables {
		keys := keysNaming(testhelper.ForeignKeyActionsOf(t, env.SQLDB, e.table), exportedColumns(e.row)...)
		assert.Equalf(t, restricted(keys), onDeletes(keys), "a key of %s names an exported column", e.table)
		for embedded, column := range e.embedded {
			named := keysNaming(testhelper.ForeignKeyActionsOf(t, env.SQLDB, embedded), column)
			require.NotEmptyf(t, named, "%s has a key on %s", embedded, column)
			assert.Equalf(t, restricted(named), onDeletes(named), "a key of %s is embedded in a row of %s", embedded, e.table)
		}
	}
}
