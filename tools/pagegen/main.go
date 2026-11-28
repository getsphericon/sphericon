// Command pagegen writes the links of the app's pages (internal/kernel/pagelinks) from the SPA's
// route tree (pagegen.Write).
package main

import (
	"log"

	"github.com/getsphericon/sphericon/internal/pagegen"
)

func main() {
	if err := pagegen.Write(); err != nil {
		log.Fatal(err)
	}
}
