package commandline

import (
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/getsphericon/sphericon/internal/doctor"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ExitNewerRelease is the exit status of `upgrade --check` when a newer release exists
// (ErrNewerRelease, ADR 0034).
const ExitNewerRelease = 10

// ExitCode is the exit status of a command that ended with err, which scripts read (ADR 0034): 0
// on success, ExitNewerRelease when `upgrade --check` found a newer release, 1 on any failure. It
// writes to stderr what the person still has to be told.
func ExitCode(err error, stderr io.Writer) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, ErrNewerRelease):
		// `upgrade --check` already said so on stdout.
		return ExitNewerRelease
	case errors.Is(err, doctor.ErrChecksFailed):
		// `doctor` already printed what failed.
		return 1
	}
	if shown, ok := validation.Shown(err); ok {
		// A module refused the input: its words are written for the person who typed it.
		_, _ = fmt.Fprintln(stderr, shown)
		return 1
	}
	slog.Error("sphericon", "err", err)
	return 1
}
