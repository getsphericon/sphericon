// Package blobstore opens the storage that holds the files the Instance keeps outside the database:
// the pictures of a Workspace's image library (ADR 0078). It is gocloud.dev/blob, opened from one
// URL the operator sets (SPHERICON_BLOB_URL), so a volume, S3 or an S3-compatible store, Google
// Cloud Storage and Azure all work through the same code, and mem:// serves the tests.
package blobstore

import (
	"context"
	"fmt"

	"gocloud.dev/blob"
	// The schemes an operator may name: file://, s3://, gs://, azblob:// and mem://.
	_ "gocloud.dev/blob/azureblob"
	_ "gocloud.dev/blob/fileblob"
	_ "gocloud.dev/blob/gcsblob"
	_ "gocloud.dev/blob/memblob"
	_ "gocloud.dev/blob/s3blob"
)

// Open opens the bucket of url, or answers nil when url is empty: the Instance then has no storage
// and refuses an upload. A url that cannot be opened is an error, which stops the start.
func Open(ctx context.Context, url string) (*blob.Bucket, error) {
	if url == "" {
		return nil, nil
	}
	bucket, err := blob.OpenBucket(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("open SPHERICON_BLOB_URL: %w", err)
	}
	return bucket, nil
}
