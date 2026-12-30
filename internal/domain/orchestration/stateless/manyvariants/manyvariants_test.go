package manyvariants_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/manyvariants"
)

func TestMoreThanTwoVariantsAreWarnedOfOnASmallAudience(t *testing.T) {
	tests := []struct {
		name                 string
		variants, recipients int
		want                 bool
	}{
		{"three on a small audience", 3, 99_999, true},
		{"three on a large one", 3, 100_000, false},
		{"two on a small audience", 2, 10, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, manyvariants.Warned(tt.variants, tt.recipients))
		})
	}
}
