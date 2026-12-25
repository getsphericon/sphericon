package commands

import (
	"context"
	"fmt"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// reencryptTimeout bounds a sweep of every stored secret.
const reencryptTimeout = 30 * time.Minute

// genkeyCommand prints a fresh SPHERICON_ENCRYPTION_KEY, so a binary or image install
// can bootstrap without the Go toolchain. Its stdout is the key and nothing else: scripts
// capture it.
func genkeyCommand() *cli.Command {
	return &cli.Command{
		Name:  "genkey",
		Usage: "print a fresh SPHERICON_ENCRYPTION_KEY",
		Action: func(_ context.Context, cmd *cli.Command) error {
			key, err := secrets.GenerateKeysetBase64()
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(Out(cmd), key)
			return nil
		},
	}
}

// keysCommand is `sphericon keys`: the Encryption key and the JWT secret as lines of an `.env` file,
// from the environment or from SPHERICON_DATA_DIR. It is the way to back up the keys the Instance
// made itself: the image has no shell to read their files with.
func keysCommand() *cli.Command {
	return &cli.Command{
		Name:  "keys",
		Usage: "print the keys of this Instance as lines of an .env file, to back them up",
		Action: func(_ context.Context, cmd *cli.Command) error {
			keys, err := config.Keys()
			if err != nil {
				return err
			}
			for _, k := range keys {
				_, _ = fmt.Fprintf(Out(cmd), "%s=%s\n", k.Variable, k.Value)
			}
			return nil
		},
	}
}

// encryptionKeyCommand is `sphericon encryption-key rotate|reencrypt|retire|adopt`, the Self-hoster's
// way through a key rotation: `rotate` adds a primary key to the keyset in
// SPHERICON_ENCRYPTION_KEY and prints the new keyset; once every replica runs it, `reencrypt`
// seals every stored secret under that key; `retire` then prints the keyset without the old keys.
// `adopt` is the way out when the key is lost (ADR 0375).
// `rotate` and `retire` print the keyset and nothing else on stdout: a script captures it.
func encryptionKeyCommand(p Program) *cli.Command {
	return Group("encryption-key", "rotate SPHERICON_ENCRYPTION_KEY, or start over when it is lost",
		&cli.Command{
			Name:   "rotate",
			Usage:  "add a new primary key to the keyset and print the new keyset",
			Action: keysetCommand(commandline.RotateKeyset),
		},
		&cli.Command{
			Name:   "retire",
			Usage:  "drop every key but the primary from the keyset and print it",
			Action: keysetCommand(commandline.RetireKeyset),
		},
		&cli.Command{
			Name:  "reencrypt",
			Usage: "seal every stored secret under the primary key; idempotent",
			Action: withCoreWithin(p, reencryptTimeout, func(ctx context.Context, cmd *cli.Command, a *app.App) error {
				reencrypt, err := a.SecretReencryption()
				if err != nil {
					return err
				}
				counts, err := reencrypt(ctx)
				return commandline.WriteReencryptionReport(Out(cmd), counts, err)
			}),
		},
		&cli.Command{
			Name:  "adopt",
			Usage: "run this database with a new key because its own is lost; the secrets stored under the lost key stay unreadable",
			Action: withCore(p, func(ctx context.Context, cmd *cli.Command, a *app.App) error {
				key, err := a.EncryptionKey()
				if err != nil {
					return err
				}
				adopted, err := key.Adopt(ctx)
				return commandline.ReportKeyAdoption(Out(cmd), adopted, err)
			}),
		},
	)
}

// keysetCommand reads the configured keyset, changes it and prints the new keyset to stdout and
// the next step to stderr.
func keysetCommand(change func(string) (commandline.KeysetChange, error)) cli.ActionFunc {
	return func(_ context.Context, cmd *cli.Command) error {
		current, err := config.EncryptionKey()
		if err != nil {
			return err
		}
		next, err := change(current)
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintln(Out(cmd), next.Keyset)
		_, _ = fmt.Fprint(cmd.Root().ErrWriter, next.Next)
		return nil
	}
}
