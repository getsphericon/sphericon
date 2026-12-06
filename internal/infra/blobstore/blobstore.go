// Package blobstore opens the storage that holds the files the Instance keeps outside the database:
// the pictures of a Workspace's image library (ADR 0078). It is gocloud.dev/blob, opened from one
// URL the operator sets (SPHERICON_BLOB_URL), so a volume, S3 or an S3-compatible store, Google
// Cloud Storage and Azure all work through the same code, and mem:// serves the tests.
package blobstore

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"gocloud.dev/blob"
	"gocloud.dev/blob/azureblob"
	"gocloud.dev/blob/fileblob"
	"gocloud.dev/blob/gcsblob"
	"gocloud.dev/blob/memblob"
	"gocloud.dev/blob/s3blob"
)

// shared is the storage an operator may name, by scheme (importing its driver registers it), and
// whether every replica of the Instance sees the same files there.
var shared = map[string]bool{
	s3blob.Scheme:    true,
	gcsblob.Scheme:   true,
	azureblob.Scheme: true,
	// A directory: only the process that mounts it sees it.
	fileblob.Scheme: false,
	// The process's memory, for tests.
	memblob.Scheme: false,
}

// Open opens the bucket of url, or answers nil when url is empty: the Instance then has no storage
// and refuses an upload. With more than one replica (SPHERICON_REPLICAS), storage one replica alone
// sees, or none, is refused: an upload would land on one replica and its address answer 404 on the
// others. A url that cannot be opened is an error too, which stops the start.
func Open(ctx context.Context, raw string, replicas int) (*blob.Bucket, error) {
	if replicas > 1 {
		if err := checkShared(raw, replicas); err != nil {
			return nil, err
		}
	}
	if raw == "" {
		return nil, nil
	}
	bucket, err := blob.OpenBucket(ctx, raw)
	if err != nil {
		return nil, fmt.Errorf("open SPHERICON_BLOB_URL: %w", err)
	}
	return bucket, nil
}

// checkShared refuses storage that not every one of the replicas sees.
func checkShared(raw string, replicas int) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("SPHERICON_BLOB_URL: %w", err)
	}
	if shared[u.Scheme] {
		return nil
	}
	var schemes []string
	for scheme, everyReplica := range shared {
		if everyReplica {
			schemes = append(schemes, scheme+"://")
		}
	}
	slices.Sort(schemes)
	return fmt.Errorf("SPHERICON_REPLICAS=%d needs SPHERICON_BLOB_URL on storage every replica shares (%s), not %q, which one replica alone sees",
		replicas, strings.Join(schemes, ", "), raw)
}
