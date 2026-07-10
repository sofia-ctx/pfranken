package usages

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/sofia-ctx/pfranken/internal/projects/crm"
	"github.com/sofia-ctx/sofia/pkg/cliflags"
)

// NewCommand returns the `usages` Cobra command (`sf pfranken usages`).
func NewCommand() *cobra.Command {
	var (
		rootFlag    string
		format      string
		maxPerGroup int
	)
	cmd := &cobra.Command{
		Use:   "usages <Symbol>",
		Short: "Where a class/symbol is used, grouped by context & layer",
		Long: `usages answers "where is this symbol used?" across the source tree in
one call — grouped by bounded context and layer — instead of the scattered
grep drill-down that inflates an agent's turn count.

  sf pfranken usages Deal
  sf pfranken usages LiveBoardBroadcaster --max-per-group 5`,
		Args:         cliflags.ExactArgsHint(1, "usages needs a symbol; try: sf pfranken usages Deal"),
		SilenceUsage: true,
	}
	cmd.Flags().StringVar(&rootFlag, "root", "", "project root (default: walk up to composer.json)")
	cmd.Flags().IntVar(&maxPerGroup, "max-per-group", 0, "cap sites shown per group (0 = all)")
	cliflags.AttachFormatFlags(cmd, &format)
	_ = cmd.RegisterFlagCompletionFunc("root", cliflags.DirOnly)

	cmd.RunE = func(_ *cobra.Command, args []string) error {
		root, err := crm.ResolveRoot(rootFlag)
		if err != nil {
			return err
		}
		return Run(Options{Root: root, Symbol: args[0], Format: format, MaxPerGroup: maxPerGroup}, os.Stdout)
	}
	return cmd
}
