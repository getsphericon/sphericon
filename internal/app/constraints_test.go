package app_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/constraintcheck"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// This package imports every module of the core, so every declaration of the core is made by the time
// the test runs. The tables an Edition owns are its own test's.
func TestEveryUniqueConstraintIsDeclaredByItsOwner(t *testing.T) {
	env := testhelper.Setup(t)

	problems := constraintcheck.Problems(t, testhelper.ProjectRoot(), constraintcheck.Module{Path: "github.com/getsphericon/sphericon", Dir: testhelper.ProjectRoot()}, env.SQLDB, func(owner string) bool { return !strings.HasPrefix(owner, "ee/") })

	assert.Empty(t, problems)
}
