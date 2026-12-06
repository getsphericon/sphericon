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

// One replica keeps its pictures on a volume of its own.
func TestOneReplicaOpensAVolume(t *testing.T) {
	bucket, err := blobstore.Open(t.Context(), "file://"+t.TempDir(), 1)
	require.NoError(t, err)
	defer cleanup.Close(bucket, "the volume")

	require.NotNil(t, bucket)
}

// Several replicas share a bucket of an object store.
func TestReplicasOpenASharedBucket(t *testing.T) {
	bucket, err := blobstore.Open(t.Context(), "s3://pictures?region=eu-west-1", 2)
	require.NoError(t, err)
	defer cleanup.Close(bucket, "the bucket")

	require.NotNil(t, bucket)
}
