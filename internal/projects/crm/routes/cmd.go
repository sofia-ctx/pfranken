package routes

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/sofia-ctx/pfranken/internal/projects/crm"
	"github.com/sofia-ctx/sofia/pkg/cliflags"
)

// NewCommand returns the `routes` Cobra command.
func NewCommand() *cobra.Command {
	var (
		rootFlag string
		format   string
	)

	cmd := &cobra.Command{
		Use:   "routes [filter]",
		Short: "Offline HTTP route map from #[Route] + #[IsGranted]",
		Long: `routes prints the API surface — method(s), path, route name, the roles
that protect it, and the controller — sourced offline from #[Route] and
#[IsGranted] attributes. No container, no debug:router, no log noise; and
unlike debug:router it joins the authorization roles.

An optional [filter] substring matches against path, name, or controller:

  sf pfranken routes                  every route, sorted by path
  sf pfranken routes /api/v1/users    only matching routes
  sf pfranken routes --root /www/project`,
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
