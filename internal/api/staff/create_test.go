package staff_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestWithoutAStaffSecretNoStaffIsCreated(t *testing.T) {
	h := newHarness(t, testhelper.WithoutStaffSecret())

	// test writes: Create is the operation under test: it refuses when no Staff secret is set
	_, err := testhelper.Module[*staffmembers.Module](h.env).Create(t.Context(), "new.staff@sphericon.test")

	require.ErrorIs(t, err, staffmembers.ErrSignInOff)
}
