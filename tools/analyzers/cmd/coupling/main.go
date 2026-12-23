// Command coupling reports the coupling of a domain context that the import rules do not show
// (`mise run coupling`): the hidden cycles and the modules that change together. It is a report to
// read the code by, not a check: most of what it lists is right as it is.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/getsphericon/sphericon/tools/analyzers/coupling"
	"github.com/getsphericon/sphericon/tools/analyzers/tier"
)

func main() {
	root := flag.String("root", ".", "the repository's root")
	domain := flag.String("context", "", "the domain context to report on, one of "+strings.Join(tier.Contexts(), ", ")+"; every one when empty")
	since := flag.String("since", "3 months ago", "the start of the history read, as git log --since takes it")
	flag.Parse()
	report, err := coupling.Read(context.Background(), *root, *domain, *since)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Print(report)
}
