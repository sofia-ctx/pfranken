// Package run implements `sf pfranken run` — runs a command inside the
// project's Docker container and returns clean, compact output. The dev loop
// otherwise wraps every `docker compose exec -T app …` in the same
// `| grep -ivE 'Module already loaded|[debug]|[info]'` ritual; this does it
// once and propagates the command's exit code.
package run

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/sofia-ctx/pfranken/internal/calllog"
	"github.com/sofia-ctx/sofia/pkg/emit"
)

// Default head/tail kept when a failed run's output is too long to dump whole.
const (
	failHead = 15
	failTail = 40
)

type Options struct {
	Root    string
	Service string   // docker compose service (default "app")
	Args    []string // command to run
	Tail    int      // keep only the last N lines after filtering (0 = all)
	Raw     bool     // skip noise filtering
	Host    bool     // run on the host (cwd=root) instead of in the container
}

// hostMode decides whether to run on the host: the --host flag, or a `make`
// target (make runs on the host but its docker-exec'd targets still emit the
// same container noise worth filtering).
func hostMode(opts Options) bool {
	if opts.Host {
		return true
	}
	return len(opts.Args) > 0 && opts.Args[0] == "make"
}

// isNoise reports whether a line is FrankenPHP/console boilerplate that
// pollutes every command's output (an extension loaded twice, debug/info
// log lines). Warnings and errors are kept.
func isNoise(line string) bool {
	if strings.Contains(line, "already loaded") {
		return true
	}
	t := strings.TrimSpace(line)
	return strings.HasPrefix(t, "[debug]") || strings.HasPrefix(t, "[info]")
}

// filterNoise drops noise lines (FrankenPHP/console boilerplate).
func filterNoise(out string) string {
	lines := strings.Split(out, "\n")
	kept := lines[:0]
	for _, ln := range lines {
		if !isNoise(ln) {
			kept = append(kept, ln)
		}
	}
	return strings.Join(kept, "\n")
}

// tailLines keeps only the last n lines; n <= 0 means keep everything.
func tailLines(out string, n int) string {
	if n <= 0 {
		return out
	}
	lines := strings.Split(out, "\n")
	if len(lines) <= n {
		return out
	}
	return strings.Join(lines[len(lines)-n:], "\n")
}

// headTail keeps the first head and last tail lines, replacing the middle with
// a single marker line that names how many lines were dropped and the escape
// hatch (--raw). A short output (<= head+tail lines) is returned unchanged.
// Used for failed runs: the fatal message is often at the top while the
// summary (FAILURES!/[ERROR]) is at the bottom — keep both ends.
func headTail(out string, head, tail int) string {
	lines := strings.Split(out, "\n")
	if len(lines) <= head+tail {
		return out
	}
	omitted := len(lines) - head - tail
	kept := make([]string, 0, head+tail+1)
	kept = append(kept, lines[:head]...)
	kept = append(kept, fmt.Sprintf("… +%d lines (--raw) …", omitted))
	kept = append(kept, lines[len(lines)-tail:]...)
	return strings.Join(kept, "\n")
}

// ensureNL appends a trailing newline unless the string is empty or already
// ends in one.
func ensureNL(s string) string {
	if s == "" || strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}

// failureMarkers signal a run that did not cleanly succeed — these force the
// full (capped) output to be kept, since their detail is what the caller needs.
var failureMarkers = []string{"error", "fail", "exception", "fatal", "not ok"}

// noiseMarkers are tolerated on a zero-exit run: a successful phpunit/Symfony
// run routinely prints deprecation/warning notices, which used to block
// summarization and dump the whole output. We count them instead.
var noiseMarkers = []string{"warning", "deprecat"}

// hasFailure reports whether out mentions a real failure marker.
func hasFailure(out string) bool {
	low := strings.ToLower(out)
	for _, k := range failureMarkers {
		if strings.Contains(low, k) {
			return true
		}
	}
	return false
}

// countNotices counts lines carrying a deprecation/warning marker.
func countNotices(out string) int {
	n := 0
	for _, ln := range strings.Split(out, "\n") {
		low := strings.ToLower(ln)
		for _, k := range noiseMarkers {
			if strings.Contains(low, k) {
				n++
				break
			}
		}
	}
	return n
}

// isSuccessTail reports whether line is a tool's own success summary
// (phpunit "OK (…)" / "OK, but …", Symfony Console "[OK] …"). Recognising it
// lets a clean run be summarized even when the body contains a scary
// substring like phpstan's "[OK] No errors".
func isSuccessTail(line string) bool {
	t := strings.TrimSpace(line)
	return t == "OK" || strings.HasPrefix(t, "OK (") ||
		strings.HasPrefix(t, "OK,") || strings.HasPrefix(t, "[OK]")
}

// isFailureTail reports whether line is a tool's own failure summary.
func isFailureTail(line string) bool {
	t := strings.TrimSpace(line)
	return strings.HasPrefix(t, "FAILURES!") || strings.HasPrefix(t, "ERRORS!") ||
		strings.HasPrefix(t, "[ERROR]")
}

// isClean decides whether a run succeeded cleanly enough to summarize. A
// recognised success/failure tail (last non-empty line) wins over substring
// scanning; otherwise a zero exit with no failure marker is clean.
func isClean(out string, runErr error) bool {
	if runErr != nil {
		return false
	}
	last := strings.TrimSpace(lastNonEmpty(out))
	if isSuccessTail(last) {
		return true
	}
	if isFailureTail(last) {
		return false
	}
	return !hasFailure(out)
}

// summarize returns a compact stand-in for a clean run — the command line plus
// the tool's own final summary line (e.g. phpunit's "OK (412 tests, …)"), with
// a "+N deprecations (--raw)" suffix when the run carried tolerated notices.
// The caller still guards with emit.SmallerOf, so a summary is never emitted
// when it would cost more than the raw output (tiny outputs stay raw).
func summarize(args []string, out string) string {
	s := "✓ " + strings.Join(args, " ")
	if last := strings.TrimSpace(lastNonEmpty(out)); last != "" {
		s += "\n" + last
	}
	if n := countNotices(out); n > 0 {
		s += fmt.Sprintf("  +%d deprecations (--raw)", n)
	}
	return s
}

func lastNonEmpty(out string) string {
	lines := strings.Split(out, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			return lines[i]
		}
	}
	return ""
}

// Run executes `docker compose exec -T <service> <args...>` in the project
// root, filters noise from the combined output, and exits with the command's
// status code.
func Run(opts Options, w io.Writer) error {
	if len(opts.Args) == 0 {
		return fmt.Errorf("nothing to run: sf pfranken run <command> (e.g. bin/console cache:clear)")
	}
	tracker := calllog.Start("crm.run", append([]string{"--service=" + opts.Service}, opts.Args...))

	var cmd *exec.Cmd
	if hostMode(opts) {
		cmd = exec.Command(opts.Args[0], opts.Args[1:]...)
	} else {
		cmd = exec.Command("docker", append([]string{"compose", "exec", "-T", opts.Service}, opts.Args...)...)
	}
	cmd.Dir = opts.Root
	cmd.Stdin = os.Stdin
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	runErr := cmd.Run()

	out := buf.String()
	if !opts.Raw {
		out = filterNoise(out)
	}
	cw := &calllog.Counter{W: w}
	switch {
	case opts.Raw:
		io.WriteString(cw, ensureNL(out)) // --raw: everything, unfiltered
	case isClean(out, runErr):
		// compact-or-raw: a clean run collapses to a one-liner, but never
		// costs more than the full output would have (emit.SmallerOf).
		compact := ensureNL(summarize(opts.Args, out))
		full := ensureNL(tailLines(out, opts.Tail)) // honour an explicit --tail
		res, _ := emit.SmallerOf(cw, []byte(compact), []byte(full))
		tracker.SetSummary(map[string]any{
			"fallback":       res.UsedRaw,
			"compact_tokens": res.CompactToks,
			"raw_tokens":     res.RawToks,
			"notices":        countNotices(out),
		})
	default:
		// problem: keep head+tail so a fatal at the top and the summary at the
		// bottom both survive; an explicit --tail overrides the default cap.
		dump := out
		if opts.Tail > 0 {
			dump = tailLines(out, opts.Tail)
		} else {
			dump = headTail(out, failHead, failTail)
		}
		io.WriteString(cw, ensureNL(dump))
		tracker.SetSummary(map[string]any{"fallback": true, "failure": true})
	}
	tracker.RecordOutput(cw)

	if runErr != nil {
		var ee *exec.ExitError
		if errors.As(runErr, &ee) {
			tracker.Finish(nil) // the command ran; non-zero is the command's, not ours
			os.Exit(ee.ExitCode())
		}
		tracker.Finish(runErr) // docker itself failed to launch
		return runErr
	}
	tracker.Finish(nil)
	return nil
}
