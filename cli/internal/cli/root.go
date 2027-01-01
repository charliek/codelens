// Package cli wires the Cobra command tree.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	clierrors "github.com/charliek/codelens/cli/internal/errors"
	"github.com/charliek/codelens/cli/internal/version"
	"github.com/spf13/cobra"
)

// Globals populated by persistent flags. resolveMode() reads flagJSON/flagTable
// to pick the output mode; resolveProjectPath reads flagProject.
var (
	flagProject string
	flagJSON    bool
	flagTable   bool
)

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "codelens",
		Short:         "Analyze JVM codebases: classes, methods, calls, cross-references, and dependencies.",
		Version:       version.Value,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetVersionTemplate("codelens-cli {{.Version}}\n")

	root.PersistentFlags().StringVarP(&flagProject, "project", "p", "", "Path to the target Gradle project (defaults to cwd)")
	root.PersistentFlags().BoolVar(&flagJSON, "json", false, "Force JSON output (default when stdout is not a TTY)")
	root.PersistentFlags().BoolVar(&flagTable, "table", false, "Force human-readable table output (default on a TTY)")
	// --json and --table are opposites; reject both at once. Marking on the
	// root command covers every subcommand because cobra merges persistent
	// flags and validates flag groups per command during execute().
	root.MarkFlagsMutuallyExclusive("json", "table")

	root.AddGroup(
		&cobra.Group{ID: "lifecycle", Title: "Server lifecycle:"},
		&cobra.Group{ID: "analyze", Title: "Code analysis:"},
		&cobra.Group{ID: "tools", Title: "Kotlin tooling:"},
	)

	root.AddCommand(
		newVersionCmd(),
		newSkillCmd(),
		newStartCmd(),
		newStopCmd(),
		newStatusCmd(),
		newRestartCmd(),
		newRefreshCmd(),
		newListCmd(),
		newClassesCmd(),
		newMethodsCmd(),
		newCallsCmd(),
		newXrefCmd(),
		newAnnotationsCmd(),
		newSourceCmd(),
		newDepsCmd(),
		newLintCmd(),
		newProjectCmd(),
	)

	return root
}

// Execute runs the root command and exits with the appropriate ExitCode.
func Execute() {
	root := newRootCmd()
	cmd, err := root.ExecuteC()
	if err == nil {
		os.Exit(int(clierrors.Success))
	}

	// Include Cobra validation errors in the skill command's JSON contract.
	if strings.HasPrefix(cmd.CommandPath()+" ", "codelens skill ") && resolveMode() == modeJSON {
		_ = json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]string{"error": err.Error()})
	} else if err.Error() != "" {
		fmt.Fprintln(os.Stderr, "Error:", err.Error())
	}
	os.Exit(int(exitCode(err)))
}

func exitCode(err error) clierrors.ExitCode {
	var cliErr *clierrors.CLIError
	if errors.As(err, &cliErr) {
		return cliErr.Code
	}
	if isUsageError(err) {
		return clierrors.InvalidUsage
	}
	return clierrors.GeneralError
}

// isUsageError returns true for Cobra errors that should map to exit code 2.
func isUsageError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	for _, prefix := range []string{
		"unknown command",
		"unknown flag",
		"unknown shorthand flag",
		"flag needs an argument",
		"invalid argument",
		"required flag(s)",
		"accepts ",
		"if any flags in the group", // cobra's MarkFlagsMutuallyExclusive violation
	} {
		if len(msg) >= len(prefix) && msg[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}
