// Package calllog is a local no-op stand-in for the private sofia
// monolith's telemetry package. It gives the copied crm command bodies the
// same public surface (Start/Tracker/Counter/Run) without pulling in the
// monolith's persistence — when pfranken runs as an sf plugin, the public
// sf host already logs the invocation, so a second write here would just
// duplicate the entry.
package calllog

import (
	"io"

	"github.com/spf13/cobra"
)

// Tracker mirrors the private package's invocation tracker but records
// nothing; every method is a no-op so callers don't need branching around
// their calllog calls.
type Tracker struct{}

// Start returns a no-op Tracker. tool and args are accepted (and ignored)
// to keep call sites unchanged.
func Start(tool string, args []string) *Tracker {
	return &Tracker{}
}

// SetSummary is a no-op.
func (t *Tracker) SetSummary(map[string]any) {}

// RecordOutput is a no-op. It accepts an io.Writer (rather than *Counter)
// so any writer — including a *Counter — satisfies it.
func (t *Tracker) RecordOutput(io.Writer) {}

// Finish is a no-op.
func (t *Tracker) Finish(err error) {}

// Counter wraps W and passes every Write straight through, so it can stand
// in wherever the real calllog.Counter is used as an io.Writer. Tokens is
// left for callers that want to inspect it; this shim never populates it.
type Counter struct {
	W      io.Writer
	Tokens int64
}

func (c *Counter) Write(p []byte) (int, error) {
	return c.W.Write(p)
}

// Run executes cmd and returns its error. name is accepted (and ignored) to
// keep the call site identical to the private calllog.Run.
func Run(cmd *cobra.Command, name string) error {
	return cmd.Execute()
}
