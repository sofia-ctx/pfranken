package run

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/sofia-ctx/pfranken/internal/projects/crm"
	"github.com/sofia-ctx/sofia/pkg/cliflags"
)

// NewCommand returns the `run` Cobra command (`sf crm run`).
func NewCommand() *cobra.Command {
	var (
		rootFlag string
		service  string
		tail     int
		raw      bool
		host     bool
	)
	cmd := &cobra.Command{
		Use:   "run <command...>",
		Short: "Run a command in the crm container with noise stripped",
		Long: `run executes a command inside the crm Docker container
(docker compose exec -T <service> …) and returns clean, compact output —
the FrankenPHP "Module … already loaded" / [debug] / [info] noise that
pollutes every console and test run is filtered out, and the command's
exit code is propagated.

Flags come before the command; everything after is passed to the
container verbatim.

  sf crm run bin/console cache:clear
  sf crm run --tail 30 ./vendor/bin/phpunit tests/User
  sf crm run make check                          # host make target, noise stripped
  sf crm run --raw bin/console debug:router      # no filtering`,
		Args:                  cliflags.MinArgs(1, "run needs a command; try: sf crm run bin/console about"),
		SilenceUsage:          true,
		DisableFlagsInUseLine: true,
	}
	cmd.Flags().SetInterspersed(false) // flags before the command; rest is the container command
	cmd.Flags().StringVar(&rootFlag, "root", "", "crm project root (overrides .env CRM_ROOT)")
	cmd.Flags().StringVar(&service, "service", "app", "docker compose service to exec into")
	cmd.Flags().IntVar(&tail, "tail", 0, "keep only the last N lines (0 = auto: clean→summary, problem→head 15 + tail 40)")
	cmd.Flags().BoolVar(&raw, "raw", false, "do not filter noise lines")
	cmd.Flags().BoolVar(&host, "host", false, "run on the host instead of the container (auto for `make`)")
	_ = cmd.RegisterFlagCompletionFunc("root", cliflags.DirOnly)

	cmd.RunE = func(_ *cobra.Command, args []string) error {
		root, err := crm.ResolveRoot(rootFlag)
		if err != nil {
			return err
		}
		return Run(Options{Root: root, Service: service, Args: args, Tail: tail, Raw: raw, Host: host}, os.Stdout)
	}
	return cmd
}
