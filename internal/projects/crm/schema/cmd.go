package schema

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/sofia-ctx/pfranken/internal/projects/crm"
	"github.com/sofia-ctx/sofia/pkg/cliflags"
)

// NewCommand returns the `schema` Cobra command.
func NewCommand() *cobra.Command {
	var (
		rootFlag string
		format   string
		list     bool
	)

	cmd := &cobra.Command{
		Use:   "schema [Entity|FQCN|table|path]",
		Short: "Offline table schema from a Doctrine ORM entity",
		Long: `schema prints a Doctrine entity's mapping — table, primary key, and the
ordered field list with column names, Doctrine types, nullable/unique
flags, plus unique constraints and relations — sourced offline from the
entity's mapping attributes (#[ORM\Column], #[ORM\Table], #[ORM\Id], ...).
No DB connection.

Input may be:
  - an entity class:  User
  - an FQCN:          App\User\Entity\User
  - a table name:     users
  - a path:           src/User/Entity/User.php

With no argument (or --list) it enumerates the available entities (class,
table, field count, path) so you can discover the real vocabulary in one
call instead of guessing names. An unknown name prints that same catalog
inline (plus a "did you mean" on a near miss), so you pick a valid name in
the same turn — no follow-up --list needed.

Replaces cat-ing the entity (mostly getters/setters) and live
information_schema queries. Economy: docs/economy/crm-schema.md.`,
		Args:         cobra.MaximumNArgs(1),
		SilenceUsage: true,
	}

	cmd.Flags().StringVar(&rootFlag, "root", "", "project root (default: walk up to composer.json)")
	cmd.Flags().BoolVar(&list, "list", false, "list available entities (class, table, fields, path)")
	cliflags.AttachFormatFlags(cmd, &format)
	_ = cmd.RegisterFlagCompletionFunc("root", cliflags.DirOnly)

	cmd.RunE = func(_ *cobra.Command, args []string) error {
		root, err := crm.ResolveRoot(rootFlag)
		if err != nil {
			return err
		}
		if list || len(args) == 0 {
			return RunList(Options{Root: root, Format: format}, os.Stdout)
		}
		return Run(Options{Root: root, Input: args[0], Format: format}, os.Stdout)
	}

	return cmd
}
