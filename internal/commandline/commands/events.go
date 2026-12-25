package commands

import (
	"context"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// eventsCommand is `sphericon events`: `list` inspects the publication metadata one Workspace or
// the Instance retained, and `replay` queues one report consumer's jobs again for the events a
// Workspace recorded in a bounded interval.
func eventsCommand(p Program) *cli.Command {
	// recorded is the --from and --before interval of recorded time, required or not.
	recorded := func(required bool) []cli.Flag {
		at := cli.TimestampConfig{Layouts: []string{time.RFC3339Nano}}
		return []cli.Flag{
			&cli.TimestampFlag{Name: flagFrom, Required: required, Usage: "inclusive recorded time, RFC3339", Config: at},
			&cli.TimestampFlag{Name: flagBefore, Required: required, Usage: "exclusive recorded time, RFC3339", Config: at},
		}
	}
	return Group("events", "inspect publication metadata and reapply retained report inputs",
		&cli.Command{
			Name:  "list",
			Usage: "inspect retained publication metadata as JSON; no payloads or queued work",
			MutuallyExclusiveFlags: []cli.MutuallyExclusiveFlags{{
				Required: true,
				Flags: [][]cli.Flag{
					{&cli.Int64Flag{Name: flagWorkspace, Usage: "Workspace id"}},
					{&cli.BoolFlag{Name: flagInstance, Usage: "only Instance facts, never Workspace facts"}},
				},
			}},
			Flags: append(recorded(false),
				&cli.StringFlag{Name: flagName, Usage: "exact domain-event name"},
				&cli.StringFlag{Name: flagEventID, Usage: "exact journal event id"},
				&cli.IntFlag{Name: flagLimit, Value: events.DefaultJournalLimit, Usage: "maximum entries in newest-first output; truncated reports omitted matches"},
			),
			Action: WithModule(p, eventHistory, func(ctx context.Context, cmd *cli.Command, history commandline.EventHistory) error {
				query := events.JournalQuery{
					Name: cmd.String(flagName), EventID: cmd.String(flagEventID),
					From: cmd.Timestamp(flagFrom), Before: cmd.Timestamp(flagBefore), Limit: cmd.Int(flagLimit),
				}
				of := commandline.JournalOf{Instance: cmd.Bool(flagInstance), WorkspaceID: cmd.Int64(flagWorkspace)}
				return history.List(ctx, Out(cmd), of, query)
			}),
		},
		&cli.Command{
			Name:  "replay",
			Usage: "queue one report consumer for a bounded recorded-time interval; no publication or external actions",
			Flags: append(recorded(true),
				&cli.Int64Flag{Name: flagWorkspace, Required: true, Usage: "Workspace id"},
				&cli.StringFlag{Name: flagConsumer, Required: true, Usage: "event_message_observation or event_broadcast_unsubscribe"},
				&cli.IntFlag{Name: flagLimit, Value: events.MaxReplayEntries, Usage: "refuse the whole selection when it exceeds this bound"},
				&cli.BoolFlag{Name: flagDryRun, Usage: "validate and count without queuing jobs"},
			),
			Action: WithModule(p, eventHistory, func(ctx context.Context, cmd *cli.Command, history commandline.EventHistory) error {
				return history.Replay(ctx, Out(cmd), cmd.Int64(flagWorkspace), events.ReplayRequest{
					Consumer: cmd.String(flagConsumer), From: cmd.Timestamp(flagFrom), Before: cmd.Timestamp(flagBefore),
					Limit: cmd.Int(flagLimit), DryRun: cmd.Bool(flagDryRun),
				})
			}),
		})
}

// eventHistory is what `sphericon events` reads and replays through: the Workspaces of the command
// app, which resolve the id an operator names, and its bus, which keeps the journal.
func eventHistory(a *app.App) (commandline.EventHistory, error) {
	ws, err := a.Workspaces()
	if err != nil {
		return commandline.EventHistory{}, err
	}
	bus, err := a.Bus()
	if err != nil {
		return commandline.EventHistory{}, err
	}
	return commandline.EventHistory{Workspaces: ws, Bus: bus}, nil
}
