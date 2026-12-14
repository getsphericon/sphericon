package validation_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

func TestUnknownAPIVersionGivesTheUnknownVersionItsRefusal(t *testing.T) {
	err := validation.UnknownAPIVersion(fmt.Errorf("wrapped: %w", apiversion.ErrUnknown))
	require.ErrorIs(t, err, validation.ErrUnknownAPIVersion)

	other := validation.UnknownAPIVersion(errors.New("other"))
	require.ErrorIs(t, other, validation.ErrPatternMismatch)
	require.NotErrorIs(t, other, validation.ErrUnknownAPIVersion)
	require.NoError(t, validation.UnknownAPIVersion(nil))
}
