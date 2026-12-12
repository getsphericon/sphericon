package blobstore_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/blobstore"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

// Storage only one process sees cannot serve the pictures of several replicas: one replica would
// store a file the others answer 404 for.
func TestStorageOneReplicaSeesIsRefusedWhenThereAreMore(t *testing.T) {
	refused := map[string]string{
		"file":  "file://" + t.TempDir(),
		"mem":   "mem://",
		"empty": "",
	}
	for name, url := range refused {
		t.Run(name, func(t *testing.T) {
			_, err := blobstore.Open(t.Context(), url, 2)
			require.ErrorContains(t, err, "SPHERICON_BLOB_URL")
		})
	}
}

// One replica keeps its pictures on a volume of its own; several share a bucket of an object store.
func TestReplicasOpenAVolumeOrASharedBucket(t *testing.T) {
	for name, tc := range map[string]struct {
		url      string
		replicas int
	}{
		"one replica opens a volume":      {"file://" + t.TempDir(), 1},
		"several replicas share a bucket": {"s3://pictures?region=eu-west-1", 2},
	} {
		t.Run(name, func(t *testing.T) {
			bucket, err := blobstore.Open(t.Context(), tc.url, tc.replicas)
			require.NoError(t, err)
			defer cleanup.Close(bucket, name)

			require.NotNil(t, bucket)
		})
	}
}
