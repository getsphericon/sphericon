package accountcheck_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/accountcheck"
)

func TestCheckable(t *testing.T) {
	assert.True(t, accountcheck.Checkable(true, true), "an authorized external account")
	assert.True(t, accountcheck.Checkable(false, false), "settings the Provider takes")
	assert.False(t, accountcheck.Checkable(false, true), "a setup that takes no check")
}
