package docslinks_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/docslinks"
)

func TestALinkIsTheBaseAndItsRegisteredPath(t *testing.T) {
	assert.Equal(t, "https://getsphericon.com/docs/operations/upgrading", docslinks.Upgrading)
}
