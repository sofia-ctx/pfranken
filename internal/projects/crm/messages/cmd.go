package messages

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/sofia-ctx/pfranken/internal/projects/crm"
	"github.com/sofia-ctx/sofia/pkg/cliflags"
)

// NewCommand returns the `messages` Cobra command (`sf pfranken messages`).
func NewCommand() *cobra.Command {
	var (
		rootFlag string
		format   string
	)
	cmd := &cobra.Command{
		Use:   "messages [filter]",
		Short: "Map of the CQRS bus: message → handler → result",
		Long: `messages lists every #[AsMessageHandler] with the message it handles and
the result it returns — the command/query bus map. Answers "what handles
XCommand" without grepping handlers.

  sf pfranken messages
  sf pfranken messages Deal        # filter by message/handler substring`,
		Args:         cobra.MaximumNArgs(1),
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
		filter := ""
		if len(args) == 1 {
			filter = args[0]
		}
		return Run(Options{Root: root, Filter: filter, Format: format}, os.Stdout)
	}
	return cmd
}
