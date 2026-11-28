package commandline_test

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/doctor"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The exit status is a contract scripts read (ADR 0034): 0 when the command did its work, 10 when
// `upgrade --check` found a newer release, 1 on any failure. A command that already printed its
// outcome gets nothing more on stderr; a refusal gets its message, written for the person.
func TestTheExitStatusOfACommandFollowsItsError(t *testing.T) {
	refused := validation.Refuse("test: refused", i18n.ErrorsNameEmpty)
	shown := i18n.T(i18n.ErrorsNameEmpty, nil) + "\n"
	cases := []struct {
		name   string
		err    error
		code   int
		stderr string
	}{
		{"success", nil, 0, ""},
		{"a newer release", fmt.Errorf("upgrade: %w", commandline.ErrNewerRelease), 10, ""},
		{"a failed check", fmt.Errorf("doctor: %w", doctor.ErrChecksFailed), 1, ""},
		{"a refusal", fmt.Errorf("create user: %w", refused), 1, shown},
		{"a refused field", validation.Fields(refused.On("name")), 1, shown},
		{"a refusal of the command line", fmt.Errorf("staff: %w", cli.Exit("no staff with email", 1)), 1, "no staff with email\n"},
		{"a fault", errors.New("db down"), 1, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var stderr bytes.Buffer
			assert.Equal(t, c.code, commandline.ExitCode(c.err, &stderr))
			assert.Equal(t, c.stderr, stderr.String())
		})
	}
}
