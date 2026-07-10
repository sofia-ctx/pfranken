// Package messages implements `sf pfranken messages` — a map of the CQRS message
// bus: each #[AsMessageHandler] handler with the message it handles and the
// result it returns. Answers "what handles XCommand / where does it go"
// without grepping handlers by hand.
package messages

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sofia-ctx/pfranken/internal/calllog"
	"github.com/sofia-ctx/sofia/pkg/php"
)

type Options struct {
	Root   string
	Filter string
	Format string
}

// Message is one message → handler → result mapping.
type Message struct {
	Kind    string `json:"kind"` // command | query | message
	Message string `json:"message"`
	Handler string `json:"handler"`
	Result  string `json:"result,omitempty"`
	File    string `json:"file"`
}

// Run collects the bus map and renders it.
func Run(opts Options, w io.Writer) error {
	tracker := calllog.Start("crm.messages", []string{"--format=" + opts.Format, opts.Filter})
	msgs, err := Collect(opts.Root)
	if err != nil {
		tracker.Finish(err)
		return err
	}
	msgs = filter(msgs, opts.Filter)
	tracker.SetSummary(map[string]any{"messages": len(msgs)})

	cw := &calllog.Counter{W: w}
	var renderErr error
	switch opts.Format {
	case "", "toon":
		renderTOON(cw, msgs)
	case "md":
		renderMarkdown(cw, msgs)
	case "json":
		renderErr = renderJSON(cw, msgs)
	default:
		renderErr = fmt.Errorf("unknown format %q (use toon|md|json)", opts.Format)
	}
	tracker.RecordOutput(cw)
	tracker.Finish(renderErr)
	return renderErr
}

// Collect scans src for #[AsMessageHandler] classes and maps each to its
// handled message and result, sorted by message name.
func Collect(root string) ([]Message, error) {
	scanRoot := filepath.Join(root, "src")
	if !dirExists(scanRoot) {
		scanRoot = root
	}
	var out []Message
	err := filepath.WalkDir(scanRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case "vendor", "node_modules", "var", ".git", "tests":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".php") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), "AsMessageHandler") {
			return nil
		}
		sym, err := php.Read(path)
		if err != nil || !hasAttr(sym.Attributes, `\AsMessageHandler`) {
			return nil
		}
		m := Message{Handler: lastSeg(sym.FQCN), File: sym.File}
		for _, meth := range sym.Methods {
			if meth.Name == "__invoke" {
				if len(meth.Params) > 0 {
					m.Message = shortType(meth.Params[0].Type)
				}
				m.Result = shortType(meth.ReturnType)
			}
		}
		if m.Message == "" {
			return nil // a handler without an __invoke message isn't useful here
		}
		m.Kind = kindOf(m.Message)
		out = append(out, m)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Message < out[j].Message })
	return out, nil
}

func kindOf(message string) string {
	switch {
	case strings.HasSuffix(message, "Command"):
		return "command"
	case strings.HasSuffix(message, "Query"):
		return "query"
	default:
		return "message"
	}
}

func filter(msgs []Message, q string) []Message {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return msgs
	}
	var out []Message
	for _, m := range msgs {
		if strings.Contains(strings.ToLower(m.Message), q) || strings.Contains(strings.ToLower(m.Handler), q) {
			out = append(out, m)
		}
	}
	return out
}

func hasAttr(attrs []php.Attr, suffix string) bool {
	for _, a := range attrs {
		if len(a.Name) >= len(suffix) && a.Name[len(a.Name)-len(suffix):] == suffix {
			return true
		}
	}
	return false
}

func shortType(t string) string {
	if t == "" {
		return ""
	}
	opt := ""
	if strings.HasPrefix(t, "?") {
		opt, t = "?", t[1:]
	}
	return opt + lastSeg(t)
}

func lastSeg(s string) string {
	if i := strings.LastIndexByte(s, '\\'); i >= 0 {
		return s[i+1:]
	}
	return s
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
