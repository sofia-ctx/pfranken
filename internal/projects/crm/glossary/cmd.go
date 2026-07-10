package glossary

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/sofia-ctx/pfranken/internal/projects/crm"
	"github.com/sofia-ctx/sofia/pkg/cliflags"
)

// NewCommand returns the `glossary` Cobra command (`sf pfranken glossary`).
func NewCommand() *cobra.Command {
	var (
		rootFlag string
		format   string
	)
	cmd := &cobra.Command{
		Use:   "glossary",
		Short: "Domain vocabulary per bounded context (entities, enums, events)",
		Long: `glossary lists the domain vocabulary per bounded context: entities,
backed enums (the domain's value vocabulary), and domain events. Helps
keep Ubiquitous Language consistent and see context boundaries at a glance.

  sf pfranken glossary
  sf pfranken glossary --md`,
		Args:         cobra.NoArgs,
		SilenceUsage: true,
	}
	cmd.Flags().StringVar(&rootFlag, "root", "", "project root (default: walk up to composer.json)")
	cliflags.AttachFormatFlags(cmd, &format)
	_ = cmd.RegisterFlagCompletionFunc("root", cliflags.DirOnly)

	cmd.RunE = func(_ *cobra.Command, _ []string) error {
		root, err := crm.ResolveRoot(rootFlag)
		if err != nil {
			return err
		}
		return Run(Options{Root: root, Format: format}, os.Stdout)
	}
	return cmd
}
