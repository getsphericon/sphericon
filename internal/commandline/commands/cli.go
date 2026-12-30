// Package commands is the command line of a Sphericon binary: the server, and the commands an operator
// runs against an Instance (migrate, doctor, upgrade, user, workspace, staff and the others). The
// commands are a driver (ADR 0111): each reads its arguments, calls one operation of a domain module
// or a use case and prints the result (internal/commandline). The program they call is built by the
// wiring (internal/app). A binary is a main that calls Main with the Edition it is built with.
package commands

import (
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/doctor"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/vocabulary/changesource"
)

// Edition is what a binary adds to the command line of the core; the zero value adds nothing.
type Edition struct {
	// App is added to the program every command calls (app.WithEdition).
	App app.Edition
	// Variables are the names of the variables of the environment the Edition reads besides the core's.
	Variables []string
	// License is the doctor's line on the License key (doctor.Seams.License).
	License func(cfg *config.Config, now time.Time) doctor.Check
	// Commands builds the Edition's own commands, listed after the core's.
	Commands func(Program) []*cli.Command
}

// Program is the program a command calls: the environment it reads and the Edition it is built with.
type Program struct {
	env     string
	edition Edition
}

// Main runs the command line of the process, built with edition, and exits with its status.
func Main(edition Edition) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := Run(ctx, edition, os.Args, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// Run runs the command line args (the program's name first) of a binary built with edition, writes
// to out and errOut, and returns the exit status.
func Run(ctx context.Context, edition Edition, args []string, out, errOut io.Writer) int {
	root := newRoot(Program{env: config.Env(), edition: edition})
	root.Writer, root.ErrWriter = out, errOut
	return commandline.ExitCode(root.Run(ctx, args), errOut)
}

// newRoot builds the `sphericon` command tree of p. Without a subcommand it serves.
func newRoot(p Program) *cli.Command {
	cli.VersionPrinter = printVersion
	root := &cli.Command{
		Name:         "sphericon",
		Usage:        "marketing automation platform",
		Version:      buildinfo.Current().Version,
		ArgValidator: refuseStrayArgs,
		// urfave hands OnUsageError down to every command that sets none of its own.
		OnUsageError: refuseUsage,
		// Every error, a cli.Exit refusal included, leaves through commandline.ExitCode in Main,
		// not through urfave's os.Exit inside Run.
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
		Action: func(ctx context.Context, _ *cli.Command) error {
			return app.Serve(ctx, p.env, app.WithEdition(p.edition.App), app.WithEditionVariables(p.edition.Variables...))
		},
		Commands: []*cli.Command{
			versionCommand(),
			genkeyCommand(),
			encryptionKeyCommand(p),
			keysCommand(),
			migrateCommand(),
			doctorCommand(p),
			upgradeCommand(),
			upgradeNotesCommand(),
			workspaceCommand(p),
			providersCommand(p),
			userCommand(p),
			staffCommand(p),
			eventsCommand(p),
			healthcheckCommand(),
		},
	}
	if p.edition.Commands != nil {
		root.Commands = append(root.Commands, p.edition.Commands(p)...)
	}
	return root
}

// refuseUsage words a usage error urfave found (a wrong flag value, a missing required flag or
// argument, flags that exclude each other) as the command line's other refusals: one line and
// where the help is, instead of urfave's help page followed by the error logged as a fault.
func refuseUsage(_ context.Context, cmd *cli.Command, err error, _ bool) error {
	return cli.Exit(fmt.Sprintf("%v (see `%s --help`)", err, cmd.FullName()), 1)
}

// refuseStrayArgs is the root's ArgValidator, which every command inherits: given more positional
// arguments than its declared Arguments take, a command fails instead of ignoring them; for a
// group or the root, that is a command name it does not know.
func refuseStrayArgs(_ context.Context, cmd *cli.Command) error {
	// urfave's own `help` inherits the validator too, and takes the command names it explains.
	if cmd.Name == "help" {
		return nil
	}
	args, takes := cmd.Args(), capacity(cmd.Arguments)
	if args.Len() <= takes {
		return nil
	}
	return cli.Exit(fmt.Sprintf("unexpected argument %q (see `%s --help`)", args.Get(takes), cmd.FullName()), 1)
}

// capacity is how many positional arguments the declared ones take: one each, and any number
// once one of them repeats.
func capacity(declared []cli.Argument) int {
	n := 0
	for _, a := range declared {
		switch a.(type) {
		case *cli.StringArg, *cli.IntArg:
			n++
		default:
			return math.MaxInt
		}
	}
	return n
}

// Now is the clock the commands read: they run outside the container that provides app.Clock, so
// it is the wall clock.
func Now() time.Time { return time.Now() }

// Out is where a command writes its result.
func Out(cmd *cli.Command) io.Writer { return cmd.Root().Writer }

// rest is the free text that runs to the end of the line, the repeated argument name.
func rest(cmd *cli.Command, name string) string { return strings.Join(cmd.StringArgs(name), " ") }

// withCore runs a staff member command against the command app of p (no listener, no
// workers), booted once the arguments have parsed, under a timeout.
func withCore(p Program, run func(ctx context.Context, cmd *cli.Command, a *app.App) error) cli.ActionFunc {
	return withCoreWithin(p, 30*time.Second, run)
}

// withCoreWithin is withCore with its own timeout, for a command that walks a whole table.
func withCoreWithin(p Program, timeout time.Duration, run func(ctx context.Context, cmd *cli.Command, a *app.App) error) cli.ActionFunc {
	return func(ctx context.Context, cmd *cli.Command) error {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		// Whoever has a shell on the server is the platform's staff, as in the Audit log (events.CLIStaff).
		ctx = events.WithChangeSource(ctx, events.ChangeSource{Kind: changesource.Staff})
		a, err := app.NewCommandApp(p.env, app.WithEdition(p.edition.App))
		if err != nil {
			return err
		}
		defer func() { app.ReportShutdown(a.Shutdown(ctx)) }()
		return run(ctx, cmd, a)
	}
}

// WithModule is withCore for a command that calls one module of the program, which get picks
// (a method expression such as (*app.App).StaffMembers).
func WithModule[M any](p Program, get func(*app.App) (M, error), run func(ctx context.Context, cmd *cli.Command, m M) error) cli.ActionFunc {
	return withCore(p, func(ctx context.Context, cmd *cli.Command, a *app.App) error {
		m, err := get(a)
		if err != nil {
			return err
		}
		return run(ctx, cmd, m)
	})
}

// Group is a command that only holds subcommands: on its own it fails instead of printing help
// and exiting 0 (refuseStrayArgs refuses a name it does not know).
func Group(name, usage string, subs ...*cli.Command) *cli.Command {
	return &cli.Command{
		Name:     name,
		Usage:    usage,
		Commands: subs,
		Action: func(_ context.Context, cmd *cli.Command) error {
			return cli.Exit(fmt.Sprintf("%s needs a command (see `%s --help`)", name, cmd.FullName()), 1)
		},
	}
}
