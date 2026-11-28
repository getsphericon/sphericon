package commandline

import (
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/doctor"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ExitNewerRelease is the exit status of `upgrade --check` when a newer release exists
// (ErrNewerRelease, ADR 0034).
const ExitNewerRelease = 10

// ExitCode is the exit status of a command that ended with err, which scripts read (ADR 0034): 0
// on success, ExitNewerRelease when `upgrade --check` found a newer release, the status of a
// refusal the command line words itself (cli.Exit, see refuse), 1 on any other failure. It writes
// to stderr what the person still has to be told; only a fault is logged.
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
	if refused, ok := errors.AsType[cli.ExitCoder](err); ok {
		// The command line refused in its own words, written for the person who typed it.
		if msg := refused.Error(); msg != "" {
			_, _ = fmt.Fprintln(stderr, msg)
		}
		return refused.ExitCode()
	}
	if shown, ok := validation.Shown(err); ok {
		// A module refused the input: its words are written for the person who typed it.
		_, _ = fmt.Fprintln(stderr, shown)
		return 1
	}
	slog.Error("sphericon", "err", err)
	return 1
}

// refuse is a refusal the command line words itself, for the person who typed the command:
// ExitCode prints it as it is and exits 1, where a fault would be logged.
func refuse(format string, args ...any) error {
	return cli.Exit(fmt.Sprintf(format, args...), 1)
}
