package wiring_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/constraintcheck"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The wiring imports every module of the Edition, so every declaration of the Edition is made by the
// time the test runs.
func TestEveryUniqueConstraintOfTheEditionIsDeclaredByItsOwner(t *testing.T) {
	env := testhelper.Setup(t)

	problems := constraintcheck.Problems(t, testhelper.ProjectRoot(), constraintcheck.Module{Path: "github.com/getsphericon/sphericon/ee", Dir: ".."}, env.SQLDB, func(owner string) bool { return strings.HasPrefix(owner, "ee/") })

	assert.Empty(t, problems)
}
