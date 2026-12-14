package validation_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

func TestUnknownAPIVersionGivesTheUnknownVersionItsRefusal(t *testing.T) {
	err := validation.UnknownAPIVersion(fmt.Errorf("wrapped: %w", apiversion.ErrUnknown))
	assert.ErrorIs(t, err, validation.ErrUnknownAPIVersion)

	other := errors.New("other")
	assert.Equal(t, other, validation.UnknownAPIVersion(other))
	assert.NoError(t, validation.UnknownAPIVersion(nil))
}
