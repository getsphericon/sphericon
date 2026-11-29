package upgrade

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/getsphericon/sphericon/internal/infra/releasehost"
)

// Source is where releases come from: a directory of downloaded files, or the release host
// (releasehost.GitHub). The Major walk asks it for versions and fetches one per step.
type Source interface {
	// Versions lists the releases it can supply for the platform (without the leading "v").
	Versions(ctx context.Context, p releasehost.Platform) ([]string, error)
	// Fetch stages one release (version without the leading "v") for the platform.
	Fetch(ctx context.Context, version string, p releasehost.Platform) (releasehost.Release, error)
}

// DirSource reads archives and checksums.txt already on the machine (`upgrade --from <dir>`).
func DirSource(dir string) Source { return dirSource(dir) }

type dirSource string

func (d dirSource) Versions(_ context.Context, p releasehost.Platform) ([]string, error) {
	suffix := fmt.Sprintf("_%s_%s.tar.gz", p.OS, p.Arch)
	entries, err := os.ReadDir(string(d))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if v, ok := strings.CutPrefix(name, "sphericon_"); ok {
			if v, ok = strings.CutSuffix(v, suffix); ok {
				out = append(out, v)
			}
		}
	}
	return out, nil
}

func (d dirSource) Fetch(_ context.Context, version string, p releasehost.Platform) (releasehost.Release, error) {
	name := releasehost.ArchiveName(version, p)
	r := releasehost.Release{
		Version:       version,
		ArchiveName:   name,
		ArchivePath:   filepath.Join(string(d), name),
		ChecksumsPath: filepath.Join(string(d), "checksums.txt"),
	}
	for _, f := range []string{r.ArchivePath, r.ChecksumsPath} {
		if _, err := os.Stat(f); err != nil {
			return releasehost.Release{}, fmt.Errorf("release %s: %w", version, err)
		}
	}
	return r, nil
}
