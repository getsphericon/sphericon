package channels_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func TestParseReadsAChannelAndRefusesAnyOtherValue(t *testing.T) {
	for _, c := range channels.All() {
		got, ok := channels.Parse(string(c))
		assert.True(t, ok, c)
		assert.Equal(t, c, got)
	}
	for _, outside := range []string{"", "fax", "Email"} {
		_, ok := channels.Parse(outside)
		assert.False(t, ok, outside)
	}
}
