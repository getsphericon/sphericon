package accountcheck_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/accountcheck"
)

func TestCheckable(t *testing.T) {
	assert.True(t, accountcheck.Checkable(true, false, false), "a Provider that authorizes by OAuth")
	assert.True(t, accountcheck.Checkable(false, true, false), "an authorized external account")
	assert.True(t, accountcheck.Checkable(false, false, true), "settings the Workspace may change")
	assert.False(t, accountcheck.Checkable(false, false, false), "a Connection the Instance operator holds")
}
