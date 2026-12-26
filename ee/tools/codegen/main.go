// Command codegen generates from the Enterprise contracts and checks them (package codegen).
//
// Governed by ee/LICENSE.
package main

import (
	"log"

	"github.com/getsphericon/sphericon/ee/codegen"
	"github.com/getsphericon/sphericon/internal/scopegen"
)

func main() {
	if err := scopegen.Write(codegen.Tables); err != nil {
		log.Fatal(err)
	}
	if err := codegen.Check("."); err != nil {
		log.Fatal(err)
	}
}
