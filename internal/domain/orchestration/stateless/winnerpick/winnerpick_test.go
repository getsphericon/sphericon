package winnerpick_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/winnerpick"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

func TestWhenAWinnerCanBePicked(t *testing.T) {
	tests := []struct {
		name    string
		test    winnerpick.Test
		hasTest bool
		byHand  bool
	}{
		{"while it sends", winnerpick.Test{Variants: 2, SendState: sendstate.Sending}, true, true},
		{"after it was sent, with no rest", winnerpick.Test{Variants: 2, SendState: sendstate.Sent}, true, true},
		{"one Variant", winnerpick.Test{Variants: 1, SendState: sendstate.Sending}, false, false},
		{"a draft", winnerpick.Test{Variants: 2, SendState: sendstate.Draft}, false, false},
		{"scheduled", winnerpick.Test{Variants: 2, SendState: sendstate.Scheduled}, false, false},
		{"cancelled", winnerpick.Test{Variants: 2, SendState: sendstate.Cancelled}, false, false},
		{"failed", winnerpick.Test{Variants: 2, SendState: sendstate.Failed}, false, false},
		{"already picked", winnerpick.Test{Variants: 2, SendState: sendstate.Sent, Picked: true}, true, false},
		{"archived", winnerpick.Test{Variants: 2, SendState: sendstate.Sent, Archived: true}, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.hasTest, tt.test.HasTest())
			assert.Equal(t, tt.byHand, tt.test.ByHand())
		})
	}
}
