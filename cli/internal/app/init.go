package app

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
	"github.com/TrialAndTemper/cech/cli/internal/projectconfig"
	"github.com/TrialAndTemper/cech/cli/internal/projectinit"
)

type initResult struct {
	Mode   string             `json:"mode"`
	OK     bool               `json:"ok"`
	Files  []projectinit.File `json:"files"`
	Errors []string           `json:"errors"`
}

func newInitCommand(stdout, stderr io.Writer, code *int) *cobra.Command {
	var opts projectinit.Options
	var asJSON bool
	cmd := &cobra.Command{
		Use:               "init",
		Short:             "pin a marketplace in the project settings of both harnesses",
		Args:              noArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, _ []string) error {
			switch {
			case !projectconfig.ValidSource(opts.Source):
				return errors.New("init --source takes https://, ssh://, git+ssh://, ssh+git://, hostless file:/// or SCP-style [user@]host:path, without credentials, a query or a fragment")
			case cmd.Flags().Changed("ref") && !projectconfig.IsTag(opts.Ref):
				return fmt.Errorf("init --ref takes vX.Y.Z or vX.Y.Z-rc.N, got %q", opts.Ref)
			case opts.Dir == "":
				return errors.New("init -C takes a directory, got \"\"")
			}
			*code = runInit(cmd, opts, asJSON, stdout, stderr)
			return nil
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&opts.Source, "source", projectinit.DefaultSource, "Git URL of the marketplace")
	flags.StringVar(&opts.Ref, "ref", "", "pin this release tag, or use the highest final release when omitted")
	flags.BoolVar(&opts.DryRun, "dry-run", false, "write nothing, and list the files init would change")
	flags.BoolVar(&asJSON, "json", false, "print one JSON object with the mode, whether init passed, files and errors")
	flags.StringVarP(&opts.Dir, "directory", "C", ".", "run in this project directory instead of the current one")
	_ = cmd.MarkFlagDirname("directory")
	return cmd
}

func runInit(cmd *cobra.Command, opts projectinit.Options, asJSON bool, stdout, stderr io.Writer) int {
	mode := "init"
	if opts.DryRun {
		mode = modeDryRun
	}
	var outputErr error
	err := projectinit.Run(cmd.Context(), opts, func(files []projectinit.File) error {
		outputErr = printInit(stdout, asJSON, initResult{Mode: mode, OK: true, Files: files, Errors: []string{}})
		return outputErr
	})
	if err == nil {
		return ExitOK
	}
	errs := leaves(err)
	result := initResult{Mode: mode, Files: []projectinit.File{}, Errors: []string{}}
	for _, e := range errs {
		result.Errors = append(result.Errors, e.Error())
	}
	if asJSON && outputErr == nil {
		outputErr = printInit(stdout, true, result)
	}
	if asJSON && outputErr != nil || !asJSON {
		for _, message := range result.Errors {
			_, _ = fmt.Fprintf(stderr, "cech: %s\n", message)
		}
		if outputErr != nil && !errors.Is(err, outputErr) {
			_, _ = fmt.Fprintf(stderr, "cech: %v\n", outputErr)
		}
	}
	if outputErr == nil && !slices.ContainsFunc(errs, func(e error) bool {
		return !errors.Is(e, marketplace.ErrUnreadable)
	}) {
		return ExitUnreachable
	}
	return ExitFailure
}

func printInit(out io.Writer, asJSON bool, result initResult) error {
	var text string
	if asJSON {
		encoded, err := json.Marshal(result, jsonOptions)
		if err != nil {
			return err
		}
		text = string(encoded) + "\n"
	} else {
		var lines strings.Builder
		for _, file := range result.Files {
			verb := file.Change
			if result.Mode == "init" {
				verb += "d"
			}
			fmt.Fprintf(&lines, "%s %s\n", verb, file.Path)
		}
		text = lines.String()
	}
	if n, err := io.WriteString(out, text); err != nil || n != len(text) {
		if err == nil {
			err = io.ErrShortWrite
		}
		return fmt.Errorf("cannot write the output: %w", err)
	}
	return nil
}
