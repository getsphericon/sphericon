package bouncestop_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/bouncestop"
)

func TestLimitReachedNeedsTheMinimumCountAndTheShare(t *testing.T) {
	tests := []struct {
		name       string
		hard, sent int
		want       bool
	}{
		{"nothing sent", 0, 0, false},
		{"below the count, whatever the share", 9, 9, false},
		{"the count at the share", 10, 200, true},
		{"the count just under the share", 10, 201, false},
		{"far over the share", 50, 100, true},
		{"the count under a tiny share", 10, 100000, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, bouncestop.LimitReached(tt.hard, tt.sent))
		})
	}
}
