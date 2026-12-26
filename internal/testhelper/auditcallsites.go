package testhelper

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// RecordAuditCallSites are the files under dirs of the repository at root that record an explicit Audit
// entry (events.RecordAudit, Bus.RecordAuditIn), so a test that lists them notices a new one. A Go module
// below them is not read: it is another one's.
func RecordAuditCallSites(t *testing.T, root string, dirs ...string) []string {
	t.Helper()
	var sites []string
	for _, dir := range dirs {
		top := filepath.Join(root, dir)
		require.NoError(t, filepath.WalkDir(top, func(path string, d os.DirEntry, err error) error {
			if _, serr := os.Stat(filepath.Join(path, "go.mod")); err == nil && d.IsDir() && path != top && serr == nil {
				return filepath.SkipDir
			}
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			src, rerr := os.ReadFile(path)
			if rerr != nil {
				return rerr
			}
			rel, relErr := filepath.Rel(root, path)
			if relErr != nil {
				return relErr
			}
			rel = filepath.ToSlash(rel)
			// Package events calls RecordAudit unqualified only on the automatic path (the
			// generated scoped-client wrappers publish through it), never an explicit entry, and
			// declares Bus.RecordAuditIn; this file names both to look for them.
			if strings.HasPrefix(rel, "internal/infra/events/") || rel == "internal/testhelper/auditcallsites.go" {
				return nil
			}
			if strings.Contains(string(src), "events.RecordAudit(") || strings.Contains(string(src), ".RecordAuditIn(") {
				sites = append(sites, rel)
			}
			return nil
		}))
	}
	slices.Sort(sites)
	return sites
}
