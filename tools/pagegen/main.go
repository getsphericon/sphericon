// Command pagegen shares page links between the SPA and the server.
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
