package tags_test

import (
	"testing"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
)

// A test of the module exercises it: its writes other than Create are the operation under test.
func TestOwnModule(t *testing.T) {
	m := &tags.Module{}
	c := &ent.Client{}
	m.Archive(c)
	m.Retire(c)
	_ = m.Create(tags.CreateInput{}) // want `^rule 10: a test writes a row inline`
}
