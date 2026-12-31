package fieldvalue_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/fieldvalue"
)

func TestExactNumbersKeepTheirValueAcrossSpellings(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.Int64().Draw(t, "whole")
		whole := json.Number(fmt.Sprintf("%d.0", n))
		assert.True(t, fieldvalue.Same(n, whole))
		assert.False(t, fieldvalue.Same(whole, string(whole)))
		fraction := rapid.IntRange(0, 999999998).Draw(t, "fraction")
		x := json.Number(fmt.Sprintf("%d.%09d", n, fraction))
		y := json.Number(fmt.Sprintf("%d.%09d", n, fraction+1))
		assert.True(t, fieldvalue.Same(x, x+"0"))
		assert.False(t, fieldvalue.Same(x, y))
		assert.Equal(t, x, fieldvalue.Stored(x))
	})
}
