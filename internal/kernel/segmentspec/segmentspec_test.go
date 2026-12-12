package segmentspec_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/segmentspec"
)

// recordedBodies are the payloads the Event source intake's tests post, the real shapes of what
// Segment and RudderStack send.
func recordedBodies(f *testing.F) [][]byte {
	f.Helper()
	files, err := filepath.Glob("../../api/sources/testdata/*/*.json")
	require.NoError(f, err)
	require.NotEmpty(f, files, "the recorded payloads moved")
	bodies := make([][]byte, 0, len(files))
	for _, file := range files {
		body, err := os.ReadFile(file)
		require.NoError(f, err)
		bodies = append(bodies, body)
	}
	return bodies
}

// Whatever arrives as a body is either a message that names its type and someone, or the one
// refusal, never a panic and never both.
func FuzzParse(f *testing.F) {
	for _, body := range recordedBodies(f) {
		f.Add(body)
	}
	f.Add([]byte(""))
	f.Add([]byte("null"))
	f.Add([]byte(`{"type":"track","userId":"u","timestamp":"not a time"}`))
	f.Fuzz(func(t *testing.T, body []byte) {
		m, err := segmentspec.Parse(body)
		refusedCleanly := err == nil || errors.Is(err, segmentspec.ErrInvalid)
		require.Truef(t, refusedCleanly, "%q: unexpected error %v", body, err)
		named := err != nil || (m.Type != "" && (m.UserID != "" || m.AnonymousID != ""))
		require.Truef(t, named, "%q: a message without a type or anyone", body)
		bare := err == nil || m.Type == ""
		require.Truef(t, bare, "%q: a message and an error together", body)
	})
}
