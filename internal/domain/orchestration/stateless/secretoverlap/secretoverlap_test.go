package secretoverlap_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/secretoverlap"
)

var now = time.Date(2026, time.November, 20, 9, 0, 0, 0, time.UTC)

func TestAnOverlapRunsUntilItsEnd(t *testing.T) {
	assert.True(t, secretoverlap.Runs(new(now.Add(time.Second)), now))
	assert.False(t, secretoverlap.Runs(new(now), now), "at its end the previous secret no longer signs")
	assert.False(t, secretoverlap.Runs(new(now.Add(-time.Second)), now))
}

func TestASecretNeverRotatedHasNoOverlap(t *testing.T) {
	assert.False(t, secretoverlap.Runs(nil, now))
}

func TestAnOverlapEndsADayAfterItsRotationStarted(t *testing.T) {
	assert.Equal(t, now.Add(24*time.Hour), secretoverlap.End(now))
}
