// Command providerguard fails when a handwritten source names a concrete external Provider instead of
// reading its manifest (rule 6, ADR 0335).
package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/getsphericon/integrations/catalog"

	"github.com/getsphericon/sphericon/internal/providerguard"
)

func main() {
	log.SetFlags(0)
	registry, err := catalog.New(catalog.Options{})
	if err != nil {
		log.Fatal(err)
	}
	manifests, err := registry.ListProviders(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	found, err := providerguard.Scan(os.DirFS("."), manifests)
	if err != nil {
		log.Fatal(err)
	}
	if len(found) > 0 {
		log.Fatalf("rule 6: source must take external Provider behavior from its manifest (ADR 0335)\n%s", strings.Join(found, "\n"))
	}
}
