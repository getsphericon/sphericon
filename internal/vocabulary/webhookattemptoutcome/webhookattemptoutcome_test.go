package webhookattemptoutcome_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptoutcome"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

func TestAnAttemptWithoutAFailureKindWasDelivered(t *testing.T) {
	assert.Equal(t, webhookattemptoutcome.Delivered, webhookattemptoutcome.Of(nil))
}

func TestAnAttemptWithAFailureKindFailed(t *testing.T) {
	assert.Equal(t, webhookattemptoutcome.Failed, webhookattemptoutcome.Of(new(webhookerror.HTTPStatus)))
	assert.Equal(t, webhookattemptoutcome.Failed, webhookattemptoutcome.Of(new(webhookerror.Timeout)))
}
