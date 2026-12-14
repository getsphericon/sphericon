package tags

import (
	"testing"

	"github.com/getsphericon/sphericon/ent"
)

// A test inside the package exercises its module as an external one does.
func TestInternal(t *testing.T) {
	m := &Module{}
	m.Archive(&ent.Client{})
	retired(m)
}

func retired(m *Module) {
	m.Retire(&ent.Client{}) // want `^rule 10: a helper of the test file writes rows through the module under test`
}
