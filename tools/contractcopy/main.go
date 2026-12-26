// Command contractcopy fails when Go, TypeScript or a fixture repeats an enum, a limit or a scope
// that a TypeSpec declaration already holds (rule 6, docs/standards/review-rules.md), and when the
// click-to-load rule misses an untrusted image field of the contract (rule 20, ADR 0132).
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/getsphericon/sphericon/internal/contractcopy"
)

func main() {
	findings, err := contractcopy.Check(".", "openapi", "ee/openapi")
	if err != nil {
		log.Fatal(err)
	}
	images, err := contractcopy.CheckImages(".", contractcopy.ConsoleSpecs)
	if err != nil {
		log.Fatal(err)
	}
	findings = append(findings, images...)
	for _, f := range findings {
		fmt.Fprintln(os.Stderr, f)
	}
	if len(findings) > 0 {
		os.Exit(1)
	}
}
