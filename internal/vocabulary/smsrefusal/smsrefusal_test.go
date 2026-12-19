package smsrefusal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/vocabulary/smsrefusal"
)

func TestParseReadsARefusalAndRefusesAnyOtherValue(t *testing.T) {
	for _, r := range smsrefusal.All() {
		got, ok := smsrefusal.Parse(string(r))
		assert.True(t, ok, r)
		assert.Equal(t, r, got)
	}
	_, ok := smsrefusal.Parse("fraud")
	assert.False(t, ok)
}
