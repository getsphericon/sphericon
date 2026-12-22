package botcheck_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/botcheck"
)

func TestCaughtTakesAFilledHoneypotOrASubmitQuickerThanAPerson(t *testing.T) {
	tests := []struct {
		name     string
		honeypot string
		after    time.Duration
		want     bool
	}{
		{"a person", "", time.Minute, false},
		{"the honeypot filled, however long it took", "https://example.com", time.Minute, true},
		{"sooner than a person can", "", 1999 * time.Millisecond, true},
		{"at the minimum", "", 2 * time.Second, false},
		{"both", "x", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, botcheck.Caught(tt.honeypot, tt.after))
		})
	}
}
