package fixtures

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"gocloud.dev/blob"
)

// StoreFiles puts the stored files of the fixture Images into bucket: every file of dir, under its
// name, which is its Image's key, with the type its bytes are, as an upload stores it. The rows are
// in images.yml and the files beside it, in images/, so a test that needs a picture its storage
// serves takes a fixture Image as it takes any other row.
func StoreFiles(ctx context.Context, bucket *blob.Bucket, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read the fixture files: %w", err)
	}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return fmt.Errorf("read the fixture file %s: %w", entry.Name(), err)
		}
		err = bucket.WriteAll(ctx, entry.Name(), data, &blob.WriterOptions{ContentType: http.DetectContentType(data)})
		if err != nil {
			return fmt.Errorf("store the fixture file %s: %w", entry.Name(), err)
		}
	}
	return nil
}
