package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/domain/content/images"
)

// DeleteImageFilesWorker deletes the stored files of the Images a Workspace's erase removed.
type DeleteImageFilesWorker struct {
	river.WorkerDefaults[images.DeleteFilesArgs]

	images *images.Module
}

// NewDeleteImageFilesWorker builds the worker that deletes the keys of a job through the image
// library.
func NewDeleteImageFilesWorker(library *images.Module) *DeleteImageFilesWorker {
	return &DeleteImageFilesWorker{images: library}
}

// Work deletes the job's keys (images.Module.DeleteKeys); a key already gone counts as deleted, so
// a retry is safe.
func (w *DeleteImageFilesWorker) Work(ctx context.Context, job *river.Job[images.DeleteFilesArgs]) error {
	return w.images.DeleteKeys(ctx, job.Args.Keys)
}
