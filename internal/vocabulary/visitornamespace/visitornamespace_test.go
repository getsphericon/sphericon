package visitornamespace_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

func TestTheNamespaceOfAVisitorIsItsEventSourcesPlatformElseTheTrackers(t *testing.T) {
	assert.Equal(t, visitornamespace.Namespace("tracker"), visitornamespace.Of(0, ""))
	assert.Equal(t, visitornamespace.Namespace("segment"), visitornamespace.Of(1, "segment"))
	assert.Panics(t, func() { visitornamespace.Of(1, "") })
}
