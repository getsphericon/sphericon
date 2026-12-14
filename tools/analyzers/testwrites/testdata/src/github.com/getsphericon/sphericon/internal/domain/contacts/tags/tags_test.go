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
	m.Advance(nil)
	m.Peek(nil)
	archived(t, m, c)
	t.Run("a subtest", func(t *testing.T) { m.Archive(c) })
}

// A helper of the test file prepares state for its callers: its write through the module under test
// needs a reason.
func archived(t *testing.T, m *tags.Module, c *ent.Client) {
	t.Helper()
	m.Archive(c) // want `^rule 10: a helper of the test file writes rows through the module under test and gives no reason that the write is what its callers check`
	m.Count(c)

	// test writes: every caller checks the archive
	m.Retire(c)
}

// A store's Step in a test writes a row.
func TestStore(t *testing.T) {
	var st ent.TagStore
	st.Swap() // want `^rule 10: a test writes a row inline`
	st.Load()
}
