package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	clierrors "github.com/charliek/codelens/cli/internal/errors"
	"github.com/charliek/codelens/cli/internal/skill"
	"github.com/spf13/cobra"
)

func newSkillCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Manage bundled agent skills",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				return clierrors.New(clierrors.InvalidUsage, "unknown skill command, expected install")
			}
			return cmd.Help()
		},
	}
	// Shadow the global Gradle path flag only for this subtree.
	var project, claude, noClaude, force bool
	cmd.PersistentFlags().BoolVar(&project, "project", false, "install into the current directory instead of your home directory")
	install := &cobra.Command{
		Use:   "install",
		Short: "Install or refresh all bundled agent skills",
		Long: "Install all bundled skills in ~/.agents/skills and link each into ~/.claude/skills.\n" +
			"Run again after upgrading CodeLens. Use --project for ./.agents/skills without\n" +
			"Claude links by default. This command works offline without a JVM.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				return clierrors.New(clierrors.InvalidUsage, "skill install takes no arguments")
			}
			if claude && noClaude {
				return clierrors.New(clierrors.InvalidUsage, "--claude and --no-claude cannot be combined")
			}
			base := os.UserHomeDir
			if project {
				base = os.Getwd
			}
			dir, err := base()
			if err != nil {
				return err
			}
			report, err := skill.Install(skill.Options{
				Base: dir, Project: project, Force: force,
				Link: claude || (!project && !noClaude),
			})
			if err != nil {
				return err
			}
			if resolveMode() == modeJSON {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(report)
			}
			out := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			for _, r := range report.Skills {
				fmt.Fprintf(out, "%s\t%s\t%s\n", r.Status, r.Dir, r.Link)
			}
			if report.Note != "" {
				fmt.Fprintln(cmd.ErrOrStderr(), report.Note)
			}
			return out.Flush()
		},
	}
	install.Flags().BoolVar(&claude, "claude", false, "create per-skill Claude links (default for user installs)")
	install.Flags().BoolVar(&noClaude, "no-claude", false, "leave Claude links untouched")
	install.Flags().BoolVar(&force, "force", false, "replace unmanaged directories, files or foreign links at all skill destinations")
	cmd.AddCommand(install)
	return cmd
}
