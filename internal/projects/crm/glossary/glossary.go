// Package glossary implements `sf pfranken glossary` — the domain vocabulary per
// bounded context: entities, backed enums (the domain's value vocabulary),
// and domain events. Supports keeping Ubiquitous Language consistent
// (crm critical rule / ADR-0012) and seeing context boundaries at a glance.
package glossary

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
	Format string
}

// Context is one bounded context's vocabulary.
type Context struct {
	Name     string   `json:"context"`
	Entities []string `json:"entities,omitempty"`
	Enums    []string `json:"enums,omitempty"`
	Events   []string `json:"events,omitempty"`
}

// Run collects the glossary and renders it.
func Run(opts Options, w io.Writer) error {
	tracker := calllog.Start("crm.glossary", []string{"--format=" + opts.Format})
	ctxs, err := Collect(opts.Root)
	if err != nil {
		tracker.Finish(err)
		return err
	}
	tracker.SetSummary(map[string]any{"contexts": len(ctxs)})

	cw := &calllog.Counter{W: w}
	var renderErr error
	switch opts.Format {
	case "", "toon":
		renderTOON(cw, ctxs)
	case "md":
		renderMarkdown(cw, ctxs)
	case "json":
		renderErr = renderJSON(cw, ctxs)
	default:
		renderErr = fmt.Errorf("unknown format %q (use toon|md|json)", opts.Format)
	}
	tracker.RecordOutput(cw)
	tracker.Finish(renderErr)
	return renderErr
}

// Collect scans src/Context/<Context>/ for entities (#[ORM\Entity]), backed enums,
// and domain events (*Event), grouped per context. src/SharedKernel/ is included as
// a peer entry so its shared value objects/events surface alongside the contexts.
func Collect(root string) ([]Context, error) {
	srcContext := filepath.Join(root, "src", "Context")
	dirs, err := os.ReadDir(srcContext)
	if err != nil {
		return nil, err
	}
	var out []Context
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		c := collectContext(filepath.Join(srcContext, d.Name()), d.Name())
		if len(c.Entities)+len(c.Enums)+len(c.Events) > 0 {
			out = append(out, c)
		}
	}
	sharedKernel := filepath.Join(root, "src", "SharedKernel")
	if info, err := os.Stat(sharedKernel); err == nil && info.IsDir() {
		c := collectContext(sharedKernel, "SharedKernel")
		if len(c.Entities)+len(c.Enums)+len(c.Events) > 0 {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func collectContext(dir, name string) Context {
	c := Context{Name: name}
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".php") {
			return nil
		}
		sym := strings.TrimSuffix(d.Name(), ".php") // PSR-4: one type per file
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		text := string(data)
		switch {
		case strings.Contains(text, `#[ORM\Entity`): // the attribute, not the ORM\EntityManager import
			c.Entities = append(c.Entities, sym)
		case strings.HasSuffix(sym, "Event"):
			c.Events = append(c.Events, sym)
		case isBackedEnum(text):
			c.Enums = append(c.Enums, sym)
		}
		return nil
	})
	sort.Strings(c.Entities)
	sort.Strings(c.Enums)
	sort.Strings(c.Events)
	return c
}

// isBackedEnum confirms the file declares an enum (via the AST, so a stray
// "enum" word in a comment/string doesn't count). Prefiltered by the caller
// only calling php.Read when cheap byte checks already matched? — here we
// gate on the keyword first to avoid parsing every file.
func isBackedEnum(text string) bool {
	if !strings.Contains(text, "enum ") {
		return false
	}
	sym, err := php.ReadString(text, "enum.php")
	return err == nil && sym.Kind == php.KindEnum
}
