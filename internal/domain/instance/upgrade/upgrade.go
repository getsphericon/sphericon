// Package upgrade replaces a bare-binary Instance's binary with a newer release without
// stopping it (ADR 0033, ADR 0034): it verifies the archive, unpacks the new binary next to
// the old one, runs the new binary's `migrate` while the old one still serves, and only then
// swaps the file atomically, keeping the old one as `.old`.
package upgrade

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"iter"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"golang.org/x/mod/semver"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/infra/releasehost"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

// Errors a caller maps to an exit code or a message.
var (
	// ErrNeedsConfirmation: the release has Upgrade notes and --yes was not given.
	ErrNeedsConfirmation = errors.New("the release has Upgrade notes: read them above and rerun with --yes")
	// ErrDowngrade: the requested release is older than the running one.
	ErrDowngrade = errors.New("refusing to downgrade")
)

const maxBinary = 1 << 30

// Options is one Upgrade step: what it installs over which binary. Where the releases come from
// and how a binary runs are the Upgrader's (Seams).
type Options struct {
	Target   string               // path of the installed binary
	Current  string               // running version, "v0.1.0" or "0.1.0"
	Version  string               // pinned release; empty = the newest the Source has
	Platform releasehost.Platform // zero = this OS and architecture
	Yes      bool                 // go past Upgrade notes
	// Service is the systemd unit the restart hint names; "" = "sphericon".
	Service string

	// seams are the Upgrader's, which Step and Walk set.
	seams Seams
	// notesConfirmed: the Walk has shown the Upgrade notes of every release it installs and
	// has the go-ahead, so a step neither prints nor asks again.
	notesConfirmed bool
	// staged is the target release already verified and unpacked by the Walk (a path next to
	// Target); the step installs it instead of fetching the archive again.
	staged string
}

// Result is what a step that installed a release left on disk.
type Result struct {
	Version string // installed release, without the leading "v"
	Binary  string // the installed path
	Old     string // the previous binary, kept next to it
}

// Seams are where an Upgrader reaches outside the process: the wiring picks them once, in New.
type Seams struct {
	// Source is where the releases come from; nil = the Upgrader's GitHub. `--from <dir>` wires
	// DirSource.
	Source Source
	// Container is where the Instance runs, which names the command to use instead inside a
	// container or on Kubernetes; nil = detect from the environment.
	Container func() Container
	// Run executes a binary and returns its stdout; nil = os/exec with the process environment
	// and stderr passed through.
	Run func(ctx context.Context, bin string, args []string) ([]byte, error)
	// PostSwap runs after the swap and says what was installed; nil = the Installed that leaves
	// the restart of Options.Service to the Self-hoster. `--restart` wires one that restarts the
	// systemd service (Systemd.PostSwap).
	PostSwap func(ctx context.Context, r Result) (Installed, error)
}

// withDefaults fills what the caller left zero.
func (o Options) withDefaults() Options {
	if o.Platform == (releasehost.Platform{}) {
		o.Platform = releasehost.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}
	}
	if o.Service == "" {
		o.Service = "sphericon"
	}
	if o.seams.PostSwap == nil {
		o.seams.PostSwap = func(_ context.Context, r Result) (Installed, error) {
			return Installed{Result: r, Service: o.Service}, nil
		}
	}
	return o
}

// begin applies the defaults, refuses inside a container and parses the running version
// ("v0.1.0"): what a Step and a Walk both start with.
func begin(o Options) (Options, string, error) {
	o = o.withDefaults()
	if kind := o.seams.Container(); kind != BareHost {
		return o, "", containerRefusal(kind)
	}
	current := buildinfo.Semver(o.Current)
	if !semver.IsValid(current) {
		return o, "", fmt.Errorf("this build is %q, not a release: install a release binary first", o.Current)
	}
	return o, current, nil
}

// Step runs one Upgrade, yielding its Progress: to the pinned release, or to the newest the
// Source has.
func (u *Upgrader) Step(ctx context.Context, o Options) iter.Seq2[Progress, error] {
	return progressOf(func(emit emitter) error {
		_, err := step(ctx, u.bind(o), emit)
		return err
	})
}

// step is Step; it returns the release the Instance runs once it is done.
func step(ctx context.Context, o Options, emit emitter) (string, error) {
	o, current, err := begin(o)
	if err != nil {
		return "", err
	}
	version, err := chooseVersion(ctx, o)
	if err != nil {
		return "", err
	}
	switch semver.Compare(buildinfo.Semver(version), current) {
	case -1:
		return "", fmt.Errorf("%w: %s is older than %s", ErrDowngrade, version, o.Current)
	case 0:
		return version, emit(AlreadyRunning{Version: version})
	}

	staged := o.staged
	if staged == "" {
		staged, err = stage(ctx, o, version, o.Target+".new")
		if err != nil {
			return "", err
		}
	}
	res, err := install(ctx, o, current, staged, version, emit)
	if err != nil {
		cleanup.Remove(staged)
		return "", err
	}
	installed, err := o.seams.PostSwap(ctx, res)
	if err != nil {
		return "", err
	}
	return version, emit(installed)
}

// stage fetches a release, checks its checksum and unpacks its binary to dst. It removes dst
// again when any of that fails.
func stage(ctx context.Context, o Options, version, dst string) (string, error) {
	rel, err := o.seams.Source.Fetch(ctx, version, o.Platform)
	if err != nil {
		return "", err
	}
	if rel.Cleanup != nil {
		defer rel.Cleanup()
	}
	if err := verify(rel); err != nil {
		return "", err
	}
	if err := unpack(rel.ArchivePath, dst); err != nil {
		cleanup.Remove(dst)
		return "", err
	}
	return dst, nil
}

func install(ctx context.Context, o Options, current, staged, version string, emit emitter) (Result, error) {
	if !o.notesConfirmed {
		if err := confirmNotes(ctx, o, staged, current, version, emit); err != nil {
			return Result{}, err
		}
	}
	out, err := o.seams.Run(ctx, staged, []string{"migrate"})
	if err != nil {
		return Result{}, fmt.Errorf("migrate with %s (nothing was swapped): %w", version, err)
	}
	if err := emit(Migrated{Version: version, Output: string(out)}); err != nil {
		return Result{}, err
	}
	old := o.Target + ".old"
	if err := swap(o.Target, staged, old); err != nil {
		return Result{}, err
	}
	return Result{Version: version, Binary: o.Target, Old: old}, nil
}

// confirmNotes yields the Upgrade notes of every release after current up to the staged
// version (the staged binary carries the changelog up to itself, so this works offline) and
// refuses with ErrNeedsConfirmation when there are some and --yes was not given.
func confirmNotes(ctx context.Context, o Options, staged, current, version string, emit emitter) error {
	notes, err := o.seams.Run(ctx, staged, []string{"upgrade-notes", "--since", current})
	if err != nil {
		return fmt.Errorf("read the Upgrade notes of %s: %w", version, err)
	}
	if len(notes) == 0 {
		return nil
	}
	if err := emit(Notes{From: current, To: version, Text: string(notes)}); err != nil {
		return err
	}
	if !o.Yes {
		return ErrNeedsConfirmation
	}
	return nil
}

// swap keeps target as old and puts staged in its place; the last step is one rename, so the
// binary is never missing.
func swap(target, staged, old string) error {
	if err := os.Remove(old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Link(target, old); err != nil {
		return fmt.Errorf("keep the old binary as %s: %w", old, err)
	}
	if err := os.Rename(staged, target); err != nil {
		cleanup.Remove(old)
		return err
	}
	return nil
}

func chooseVersion(ctx context.Context, o Options) (string, error) {
	if o.Version != "" {
		if !semver.IsValid(buildinfo.Semver(o.Version)) {
			return "", fmt.Errorf("%q is not a version", o.Version)
		}
		return buildinfo.Bare(o.Version), nil
	}
	versions, err := o.seams.Source.Versions(ctx, o.Platform)
	if err != nil {
		return "", err
	}
	valid := lo.Filter(versions, func(v string, _ int) bool { return semver.IsValid(buildinfo.Semver(v)) })
	if len(valid) == 0 {
		return "", fmt.Errorf("no release for %s/%s found", o.Platform.OS, o.Platform.Arch)
	}
	return slices.MaxFunc(valid, func(a, b string) int {
		return semver.Compare(buildinfo.Semver(a), buildinfo.Semver(b))
	}), nil
}

// verify checks the archive's sha256 against its line in checksums.txt.
func verify(rel releasehost.Release) error {
	sums, err := os.ReadFile(rel.ChecksumsPath)
	if err != nil {
		return err
	}
	want := ""
	for line := range strings.SplitSeq(string(sums), "\n") {
		if f := strings.Fields(line); len(f) == 2 && strings.TrimPrefix(f[1], "*") == rel.ArchiveName {
			want = f[0]
		}
	}
	if want == "" {
		return fmt.Errorf("checksum: %s has no entry in checksums.txt", rel.ArchiveName)
	}
	f, err := os.Open(rel.ArchivePath)
	if err != nil {
		return err
	}
	defer cleanup.Close(f, "archive")
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, want) {
		return fmt.Errorf("checksum mismatch for %s: expected %s, got %s", rel.ArchiveName, want, got)
	}
	return nil
}

// unpack writes the archive's sphericon binary to dst.
func unpack(archive, dst string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer cleanup.Close(f, "archive")
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer cleanup.Close(gz, "archive reader")
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%s has no sphericon binary", filepath.Base(archive))
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg || path.Base(h.Name) != "sphericon" {
			continue
		}
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, io.LimitReader(tr, maxBinary))
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		return err
	}
}

// Container is where an Instance runs, as far as replacing its binary goes.
type Container string

// The places an Instance runs.
const (
	// BareHost is a binary on a host of its own: the upgrade replaces it.
	BareHost Container = ""
	// Docker is a container (Docker, Podman): the image is pulled again.
	Docker Container = "docker"
	// Helm is a pod on Kubernetes: the chart is upgraded.
	Helm Container = "helm"
)

// DetectContainer says where the Instance runs, from its environment.
func DetectContainer() Container {
	if os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		return Helm
	}
	for _, marker := range []string{"/.dockerenv", "/run/.containerenv"} {
		if _, err := os.Stat(marker); err == nil {
			return Docker
		}
	}
	return BareHost
}

func containerRefusal(kind Container) error {
	if kind == Helm {
		return errors.New("this Instance runs on Kubernetes: upgrade it with `helm upgrade sphericon oci://ghcr.io/getsphericon/charts/sphericon --version <version> --reuse-values`, not by replacing a binary in an image")
	}
	return errors.New("this Instance runs in a container: upgrade it with `docker pull ghcr.io/getsphericon/sphericon:<version>` and recreate the container, not by replacing a binary in an image")
}

// execRun runs bin and returns its stdout; its stderr passes through to the operator's.
func execRun(ctx context.Context, bin string, args []string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stderr = os.Stderr
	return cmd.Output()
}
