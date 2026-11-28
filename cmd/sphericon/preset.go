package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/getsphericon/sphericon/internal/commandline"
	"github.com/getsphericon/sphericon/internal/domain/sending/preset"
)

// presetCommand groups the commands on Presets (ADR 0037).
func presetCommand() *cli.Command {
	return group("preset", "work with Presets, the declarative description of a provider's callbacks",
		presetTestCommand(), presetSchemaCommand())
}

// presetSchemaCommand prints the JSON Schema of the Preset file, for an editor.
func presetSchemaCommand() *cli.Command {
	return &cli.Command{
		Name:  "schema",
		Usage: "print the JSON Schema of the Preset file",
		Action: func(_ context.Context, cmd *cli.Command) error {
			_, err := out(cmd).Write(preset.Schema)
			return err
		},
	}
}

// presetTestCommand runs a Preset's own tests, or verification and transform on a
// sample, before a Self-hoster points a provider at the file.
func presetTestCommand() *cli.Command {
	return &cli.Command{
		Name:      "test",
		Usage:     "run a Preset's tests, or its verification and transform on a sample payload",
		ArgsUsage: "<file | built-in name>",
		Arguments: []cli.Argument{&cli.StringArg{Name: flagPreset, Required: true}},
		// A --header value such as a Standard Webhooks signature holds commas.
		DisableSliceFlagSeparator: true,
		Description: "Without --payload, runs the `tests` the Preset carries and prints PASS or FAIL for each case.\n" +
			"With --payload, verifies the sample with the Preset's scheme (--header name=value and\n" +
			"--param name=value, repeatable, supply the request headers and the Integration's params,\n" +
			"secrets included; --url the URL it was posted to, for a scheme that signs it) and prints\n" +
			"the facts it makes (Delivery notices, Inbound messages and Reachability changes), or the\n" +
			"reason it was refused.",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: flagPayload, Usage: "file holding the raw request body to run the Preset on"},
			&cli.StringFlag{Name: flagURL, Usage: "the full URL the sample was posted to, query included"},
			&cli.StringSliceFlag{Name: flagHeader, Usage: "request header of the sample, name=value"},
			&cli.StringSliceFlag{Name: flagParam, Usage: "Integration param of the sample, name=value"},
			&cli.TimestampFlag{Name: flagNow, Usage: "the clock for the sample, an RFC 3339 time (default: now)", Config: cli.TimestampConfig{Layouts: []string{time.RFC3339}}},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			p, err := preset.Open(cmd.StringArg(flagPreset))
			if err != nil {
				return err
			}
			if cmd.String(flagPayload) == "" {
				results := preset.New(preset.NewSNSCertificates(), now).RunTests(ctx, p)
				return commandline.WritePresetTests(out(cmd), p.Name(), results)
			}
			in, err := sample(cmd)
			if err != nil {
				return err
			}
			at := now()
			if cmd.IsSet(flagNow) {
				at = cmd.Timestamp(flagNow)
			}
			engine := preset.New(preset.NewSNSCertificates(), func() time.Time { return at })
			res, err := engine.Handle(ctx, p, in)
			return commandline.WritePresetSample(out(cmd), res, err)
		},
	}
}

// sample reads the --payload, --url, --header and --param flags of `preset test`.
func sample(cmd *cli.Command) (preset.HandleInput, error) {
	body, err := os.ReadFile(cmd.String(flagPayload))
	if err != nil {
		return preset.HandleInput{}, err
	}
	header := http.Header{}
	if err := pairs(cmd.StringSlice(flagHeader), header.Set); err != nil {
		return preset.HandleInput{}, fmt.Errorf("--header: %w", err)
	}
	params := preset.Params{}
	if err := pairs(cmd.StringSlice(flagParam), func(k, v string) { params[k] = v }); err != nil {
		return preset.HandleInput{}, fmt.Errorf("--param: %w", err)
	}
	return preset.HandleInput{
		Request: preset.Request{URL: cmd.String(flagURL), Header: header, Body: body},
		Params:  params,
	}, nil
}

// pairs reads repeated name=value flags and hands each pair to set.
func pairs(items []string, set func(name, value string)) error {
	for _, it := range items {
		k, v, ok := strings.Cut(it, "=")
		if !ok || k == "" {
			return fmt.Errorf("%q is not name=value", it)
		}
		set(k, v)
	}
	return nil
}
