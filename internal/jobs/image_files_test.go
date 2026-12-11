package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A key already gone counts as deleted, so a retry of the job, or a run after a partial one, is safe.
func TestDeleteImageFilesDeletesTheKeysAndCountsAGoneKeyAsDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	library := testhelper.Module[*images.Module](env)
	worker := jobs.NewDeleteImageFilesWorker(library)
	args := images.DeleteFilesArgs{Keys: []string{fixtures.ImageUmbrellaBannerKey, "0123456789abcdef0123456789abcdef.png"}}

	first := worker.Work(t.Context(), job(args))
	_, gone := library.Open(t.Context(), fixtures.ImageUmbrellaBannerKey)
	again := worker.Work(t.Context(), job(args))

	require.NoError(t, first)
	assert.ErrorIs(t, gone, images.ErrNotFound)
	require.NoError(t, again)
}
