package slice

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/sofia-ctx/pfranken/internal/projects/crm"
	"github.com/sofia-ctx/sofia/pkg/cliflags"
)

// NewCommand returns the `slice` Cobra command (`sf pfranken slice`).
func NewCommand() *cobra.Command {
	var (
		rootFlag string
		format   string
	)
	cmd := &cobra.Command{
		Use:   "slice <Feature|Context/Feature>",
		Short: "One-screen map of a vertical feature slice (CQRS)",
		Long: `slice summarises a vertical feature slice instead of reading its 5–6
files: the command/query and its fields, the handler (message → result +
deps), the result DTO, the HTTP route + roles, the slice's files, and
whether it has a test.

  sf pfranken slice CompleteTask
  sf pfranken slice Sales/CompleteTask     # disambiguate by context`,
		Args:         cliflags.ExactArgsHint(1, "slice needs a feature name; try: sf pfranken messages"),
		SilenceUsage: true,
	}
	cmd.Flags().StringVar(&rootFlag, "root", "", "project root (default: walk up to composer.json)")
	cliflags.AttachFormatFlags(cmd, &format)
	_ = cmd.RegisterFlagCompletionFunc("root", cliflags.DirOnly)

	cmd.RunE = func(_ *cobra.Command, args []string) error {
		root, err := crm.ResolveRoot(rootFlag)
		if err != nil {
			return err
		}
		return Run(Options{Root: root, Input: args[0], Format: format}, os.Stdout)
	}
	return cmd
}
