package modulewrites_test

import (
	"testing"

	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/infra/devdb"
)

func TestModuleCreate(t *testing.T) {
	m := &tags.Module{}
	_ = m.Create(tags.CreateInput{Name: "a"}) // want `^rule 10: a test writes a row inline`
	_ = m.CreateMany(tags.CreateInput{})      // want `^rule 10:`
	_ = tags.Create(tags.CreateInput{})       // want `^rule 10:`
	_ = m.Rename(1, "b")

	// test writes: the module's Create is the subject
	_ = m.Create(tags.CreateInput{Name: "a"})

	_ = devdb.Create("host=localhost")
}
