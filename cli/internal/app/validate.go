package app

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
	"github.com/TrialAndTemper/cech/cli/internal/validate"
)

type validateResult struct {
	OK       bool               `json:"ok"`
	Findings []validate.Finding `json:"findings"`
	Errors   []string           `json:"errors"`
}

func newValidateCommand(stdout, stderr io.Writer, code *int) *cobra.Command {
	var asJSON bool
	var dir string
	c := &cobra.Command{
		Use:               "validate",
		Short:             "check a marketplace's plugins against CECH and Agent Skills rules",
		Long:              "Check a marketplace's plugins against CECH and Agent Skills rules offline.\nWarnings do not fail validation.",
		Args:              noArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(*cobra.Command, []string) error {
			if dir == "" {
				return errors.New("validate -C takes a directory, got \"\"")
			}
			*code = runValidate(dir, asJSON, stdout, stderr)
			return nil
		},
	}
	c.Flags().StringVarP(&dir, "directory", "C", ".", "run in this directory, the marketplace's root, instead of the current one")
	_ = c.MarkFlagDirname("directory")
	c.Flags().BoolVar(&asJSON, "json", false, "print one JSON object with whether it passed, the findings, and source errors")
	return c
}

func runValidate(dir string, asJSON bool, stdout, stderr io.Writer) int {
	res := validateResult{Findings: []validate.Finding{}, Errors: []string{}}
	root, err := os.OpenRoot(dir)
	if err != nil {
		err = marketplace.Unreadable(err)
	} else {
		defer func() { _ = root.Close() }()
		res.Findings, err = validate.Check(root)
	}
	code := ExitOK
	for _, e := range leaves(err) {
		res.Errors = append(res.Errors, e.Error())
		switch {
		case !errors.Is(e, marketplace.ErrUnreadable):
			code = ExitFailure
		case code == ExitOK:
			code = ExitUnreachable
		}
	}
	for _, finding := range res.Findings {
		if finding.Severity == validate.Error {
			code = ExitFailure
			break
		}
	}
	res.OK = code == ExitOK
	if asJSON {
		out, err := json.Marshal(res, jsonOptions)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "cech: %v\n", err)
			return ExitFailure
		}
		if write(stdout, stderr, string(out)+"\n") != ExitOK {
			return ExitFailure
		}
		return code
	}
	var out strings.Builder
	for _, f := range res.Findings {
		_, _ = fmt.Fprintf(&out, "%s: %s: %s\n", f.Path, f.Severity, f.Message)
	}
	if write(stdout, stderr, out.String()) != ExitOK {
		return ExitFailure
	}
	for _, msg := range res.Errors {
		_, _ = fmt.Fprintf(stderr, "cech: %s\n", msg)
	}
	return code
}
