package fieldpath_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
)

func TestIndexPutsTheIndexInBracketsAfterTheParent(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "steps[3]", fieldpath.Index("steps", 3))
	assert.Equal(t, "a.b[0]", fieldpath.Index("a.b", 0))
}
