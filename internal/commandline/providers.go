package commandline

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/getsphericon/sphericon/ent"
)

// ReportProviderWithdrawal prints the Connections affected by a proposed Provider withdrawal.
func ReportProviderWithdrawal(out io.Writer, rows []*ent.Connection, err error) error {
	if err != nil {
		return err
	}
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(table, "WORKSPACE ID\tCONNECTION ID\tNAME\tPAUSED")
	for _, row := range rows {
		_, _ = fmt.Fprintf(table, "%d\t%d\t%q\t%t\n", row.WorkspaceID, row.ID, row.Name, row.Paused)
	}
	return table.Flush()
}
