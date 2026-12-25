// Command sphericon is the one binary: the server, and the commands an operator runs against an
// Instance (migrate, doctor, upgrade, user, workspace, staff and the others). The commands
// are a driver (ADR 0111): each reads its arguments, calls one operation of a domain module or a
// use case and prints the result. The program they call is built by the wiring (internal/app).
package main

import (
	"context"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/ee/domain/identity/servicecredentials"
	"github.com/getsphericon/sphericon/ee/wiring"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
)

// core is what the staff member commands call: the domain modules and use cases of the program
// the command app builds, each built only when a command asks for it. The program implements it.
type core interface {
	ConnectionWithdrawal() (*connections.Withdrawal, error)
	ProvisionManaged(ctx context.Context, workspaceID int64, input integrations.ManagedInput) (integrations.View, error)
	Suspender() (*suspension.Suspender, error)
	SecondFactors() (*secondfactors.Module, error)
	SignUp() (*signup.OwnerCreation, error)
	StaffMembers() (*staffmembers.Module, error)
	ServiceCredentials() (*servicecredentials.Module, error)
	SecretReencryption() (app.SecretReencryption, error)
	EncryptionKey() (*instancestates.EncryptionKey, error)
	Workspaces() (*workspaces.Module, error)
	Bus() (*events.Bus, error)
}

// edition is the Edition this program is built with; the doctor, which builds no program, takes its
// check of the License key apart (doctorCommand).
var edition = app.WithEdition(wiring.Edition)

// program is the command app with the modules of the Edition its commands call.
type program struct{ *app.App }

// ServiceCredentials is the Edition's Service credentials module.
func (p program) ServiceCredentials() (*servicecredentials.Module, error) {
	return wiring.ServiceCredentials(p.App)
}

// newRoot builds the `sphericon` command tree for the environment env. Without a subcommand it
// serves.
func newRoot(env string) *cli.Command {
	cli.VersionPrinter = printVersion
	root := &cli.Command{
		Name:         "sphericon",
		Usage:        "marketing automation platform",
		Version:      buildinfo.Current().Version,
		ArgValidator: refuseStrayArgs,
		// urfave hands OnUsageError down to every command that sets none of its own.
		OnUsageError: refuseUsage,
		// Every error, a cli.Exit refusal included, leaves through commandline.ExitCode in main,
		// not through urfave's os.Exit inside Run.
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
		Action: func(ctx context.Context, _ *cli.Command) error {
			return app.Serve(ctx, env, edition)
		},
		Commands: []*cli.Command{
			versionCommand(),
			genkeyCommand(),
			encryptionKeyCommand(env),
			keysCommand(),
			migrateCommand(),
			doctorCommand(env),
			upgradeCommand(),
			upgradeNotesCommand(),
			workspaceCommand(env),
			providersCommand(env),
			userCommand(env),
			staffCommand(env),
			serviceCredentialCommand(env),
			eventsCommand(env),
			healthcheckCommand(),
		},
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

// now is the clock the commands read: they run outside the container that provides app.Clock, so
// it is the wall clock.
func now() time.Time { return time.Now() }

// out is where a command writes its result.
func out(cmd *cli.Command) io.Writer { return cmd.Root().Writer }

// rest is the free text that runs to the end of the line, the repeated argument name.
func rest(cmd *cli.Command, name string) string { return strings.Join(cmd.StringArgs(name), " ") }

// withCore runs a staff member command against the command app of env (no listener, no
// workers), booted once the arguments have parsed, under a timeout.
func withCore(env string, run func(ctx context.Context, cmd *cli.Command, c core) error) cli.ActionFunc {
	return withCoreWithin(env, 30*time.Second, run)
}

// withCoreWithin is withCore with its own timeout, for a command that walks a whole table.
func withCoreWithin(env string, timeout time.Duration, run func(ctx context.Context, cmd *cli.Command, c core) error) cli.ActionFunc {
	return func(ctx context.Context, cmd *cli.Command) error {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		a, err := app.NewCommandApp(env, edition)
		if err != nil {
			return err
		}
		defer func() { app.ReportShutdown(a.Shutdown(ctx)) }()
		return run(ctx, cmd, program{a})
	}
}

// withModule is withCore for a command that calls one module of the core, which get picks
// (a method expression such as core.StaffMembers).
func withModule[M any](env string, get func(core) (M, error), run func(ctx context.Context, cmd *cli.Command, m M) error) cli.ActionFunc {
	return withCore(env, func(ctx context.Context, cmd *cli.Command, c core) error {
		m, err := get(c)
		if err != nil {
			return err
		}
		return run(ctx, cmd, m)
	})
}

// group is a command that only holds subcommands: on its own it fails instead of printing help
// and exiting 0 (refuseStrayArgs refuses a name it does not know).
func group(name, usage string, subs ...*cli.Command) *cli.Command {
	return &cli.Command{
		Name:     name,
		Usage:    usage,
		Commands: subs,
		Action: func(_ context.Context, cmd *cli.Command) error {
			return cli.Exit(fmt.Sprintf("%s needs a command (see `%s --help`)", name, cmd.FullName()), 1)
		},
	}
}
