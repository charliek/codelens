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
				return clierrors.New(clierrors.InvalidUsage, "unknown skill command, expected install, status or uninstall")
			}
			return cmd.Help()
		},
	}
	// Shadow the global Gradle path flag only for this subtree.
	var project, claude, noClaude, force bool
	cmd.PersistentFlags().BoolVar(&project, "project", false, "use the current directory instead of your home directory")
	base := func() (string, error) {
		if project {
			return os.Getwd()
		}
		return os.UserHomeDir()
	}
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

	status := &cobra.Command{
		Use:   "status",
		Short: "Show which bundled skills are installed, edited or outdated",
		Long: "Show what is installed in ~/.agents/skills, which version of CodeLens wrote it, whether\n" +
			"it was edited since, and whether this version ships other files. Reads only.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				return clierrors.New(clierrors.InvalidUsage, "skill status takes no arguments")
			}
			dir, err := base()
			if err != nil {
				return err
			}
			report, err := skill.Status(dir, project)
			if err != nil {
				return err
			}
			if resolveMode() == modeJSON {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(report)
			}
			out := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			for _, e := range report.Skills {
				fmt.Fprintf(out, "%s\t%s\t%s\n", e.Summary(), e.Dir, e.Link)
			}
			return out.Flush()
		},
	}
	uninstall := &cobra.Command{
		Use:   "uninstall",
		Short: "Remove the bundled skills that CodeLens installed",
		Long: "Remove all bundled skills from ~/.agents/skills, and the links to them in ~/.claude/skills.\n" +
			"A copy that was edited, or might have been, needs --force. One that CodeLens did not\n" +
			"write stays, even with --force.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				return clierrors.New(clierrors.InvalidUsage, "skill uninstall takes no arguments")
			}
			dir, err := base()
			if err != nil {
				return err
			}
			removal, err := skill.Uninstall(skill.Options{Base: dir, Project: project, Force: force})
			if err != nil {
				return err
			}
			if resolveMode() == modeJSON {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(removal)
			}
			out := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			for _, r := range removal.Skills {
				fmt.Fprintf(out, "%s\t%s\t%s\n", r.Status, r.Dir, r.Link)
			}
			return out.Flush()
		},
	}
	uninstall.Flags().BoolVar(&force, "force", false, "remove skills that were edited")
	cmd.AddCommand(install, status, uninstall)
	return cmd
}
