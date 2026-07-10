// Standalone pfranken binary. Assembles the crm project's tools (Doctrine +
// Symfony + CQRS structural readers) into a single root so the public sofia
// host can ship them as one hybrid plugin exec.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/sofia-ctx/pfranken/internal/calllog"
	"github.com/sofia-ctx/pfranken/internal/projects/crm/glossary"
	"github.com/sofia-ctx/pfranken/internal/projects/crm/messages"
	"github.com/sofia-ctx/pfranken/internal/projects/crm/routes"
	"github.com/sofia-ctx/pfranken/internal/projects/crm/run"
	"github.com/sofia-ctx/pfranken/internal/projects/crm/schema"
	"github.com/sofia-ctx/pfranken/internal/projects/crm/slice"
	"github.com/sofia-ctx/pfranken/internal/projects/crm/usages"
)

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "pfranken",
		Short: "Pragmatic FrankenPHP tools — Doctrine/Symfony/CQRS structure for the pfranken stack",
	}
	root.AddCommand(schema.NewCommand())
	root.AddCommand(routes.NewCommand())
	root.AddCommand(slice.NewCommand())
	root.AddCommand(messages.NewCommand())
	root.AddCommand(glossary.NewCommand())
	root.AddCommand(usages.NewCommand())
	root.AddCommand(run.NewCommand())
	return root
}

func main() {
	if err := calllog.Run(newRoot(), "pfranken"); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
