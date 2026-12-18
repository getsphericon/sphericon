// Command contractcopy fails when Go, TypeScript or a fixture repeats an enum, a limit or a scope
// that a TypeSpec declaration already holds, and when a TypeSpec enum lists the members of another
// instead of spreading it (rule 6, docs/standards/review-rules.md), and when the click-to-load rule
// misses an untrusted image field of the contract (rule 20, ADR 0132).
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/getsphericon/sphericon/internal/contractcopy"
)

func main() {
	findings, err := contractcopy.Check(".", "openapi")
	if err != nil {
		log.Fatal(err)
	}
	images, err := contractcopy.CheckImages(".", "openapi")
	if err != nil {
		log.Fatal(err)
	}
	findings = append(findings, images...)
	tsp, err := contractcopy.CheckTypeSpec(".")
	if err != nil {
		log.Fatal(err)
	}
	findings = append(findings, tsp...)
	for _, f := range findings {
		fmt.Fprintln(os.Stderr, f)
	}
	if len(findings) > 0 {
		os.Exit(1)
	}
}
