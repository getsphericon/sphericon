// Command surfacecheck lists imports and symbols that cross HTTP driver boundaries.
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/getsphericon/sphericon/internal/surfacecheck"
)

func main() {
	log.SetFlags(0)
	dependencies, err := surfacecheck.Dependencies(os.DirFS("."))
	if err != nil {
		log.Fatal(err)
	}
	for _, dependency := range dependencies {
		if _, err := fmt.Fprintln(os.Stdout, dependency); err != nil {
			log.Fatal(err)
		}
	}
}
