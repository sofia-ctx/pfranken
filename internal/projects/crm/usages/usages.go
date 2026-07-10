// Package usages answers "where is this symbol used?" across the crm source
// tree in one call — grouped by bounded context and layer — instead of the
// scattered grep drill-down that inflates an agent's turn count (the crm A/B
// measured ~16 greps for one comprehension task; see docs/economy/crm-usages.md).
package usages

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"

	"github.com/sofia-ctx/pfranken/internal/calllog"
	"github.com/sofia-ctx/sofia/pkg/codectx"
	"github.com/sofia-ctx/sofia/pkg/matcher"
	"github.com/sofia-ctx/sofia/pkg/walker"
)

type Options struct {
	Root        string
	Symbol      string
	Format      string // "toon" | "md" | "json"
	MaxPerGroup int    // 0 = unlimited
}

// Site is one reference to the symbol.
type Site struct {
	File      string `json:"file"`
	Line      int    `json:"line"`
	Enclosing string `json:"enclosing,omitempty"`
}

// Group bundles sites sharing a (context, layer).
type Group struct {
	Context string `json:"context"`
	Layer   string `json:"layer"`
	Sites   []Site `json:"sites"`
}

// Result is the structured usage map for one symbol.
type Result struct {
	Symbol     string  `json:"symbol"`
	Definition string  `json:"definition,omitempty"`
	Files      int     `json:"files"`
	Sites      int     `json:"sites"`
	Groups     []Group `json:"groups"`
}

// Run collects usages and renders to w.
func Run(opts Options, w io.Writer) error {
	tracker := calllog.Start("crm.usages", []string{"--format=" + opts.Format, opts.Symbol})
	res, err := Collect(opts)
	if err != nil {
		tracker.Finish(err)
		return err
	}
	tracker.SetSummary(map[string]any{
		"symbol": res.Symbol, "files": res.Files,
		"sites": res.Sites, "groups": len(res.Groups),
	})
	cw := &calllog.Counter{W: w}
	var rerr error
	switch opts.Format {
	case "", "toon":
		renderTOON(cw, res, opts.MaxPerGroup)
	case "md":
		renderMarkdown(cw, res, opts.MaxPerGroup)
	case "json":
		rerr = renderJSON(cw, res)
	default:
		rerr = fmt.Errorf("unknown format %q (use toon|md|json)", opts.Format)
	}
	tracker.RecordOutput(cw)
	tracker.Finish(rerr)
	return rerr
}

// DefaultIgnoreDirs are the directories skipped while walking <root>/src —
// heavy, machine-managed trees that never hold Doctrine/Symfony source.
var DefaultIgnoreDirs = map[string]bool{
	"vendor": true, "node_modules": true, "var": true, ".git": true,
}

// Collect searches <root>/src for word-bound references to the symbol and
// groups them by bounded context + layer. It walks the tree sequentially
// (matcher.ScanFile per .php file, codectx.Enclosing for the hit's scope) —
// the same primitives sofia's own `grep` composes, minus the worker pool,
// which a single-symbol plugin scan doesn't need.
func Collect(opts Options) (*Result, error) {
	sym := strings.TrimSpace(opts.Symbol)
	if sym == "" {
		return nil, fmt.Errorf("empty symbol; try: sf pfranken usages Deal")
	}

	srcRoot := filepath.Join(opts.Root, "src")
	files, walkErrs := walker.Files(walker.Options{
		Root:       srcRoot,
		IgnoreDirs: DefaultIgnoreDirs,
		Exts:       map[string]bool{".php": true},
	})

	mopts := matcher.Options{
		Patterns:  []string{sym},
		Case:      true,
		WordBound: true,
	}

	res := &Result{Symbol: sym}
	byKey := map[string]*Group{}
	fileSet := map[string]bool{}
	for path := range files {
		hits, lines, err := matcher.ScanFile(path, mopts)
		if err != nil {
			continue // binary / over-long-line files are skipped, not fatal
		}
		if len(hits) == 0 {
			continue
		}
		rel := relTo(opts.Root, path)
		ctx, layer := deriveLoc(rel)
		for _, h := range hits {
			if res.Definition == "" && isDefinition(h.Text, sym) {
				res.Definition = rel
			}
			key := ctx + "\x00" + layer
			g := byKey[key]
			if g == nil {
				g = &Group{Context: ctx, Layer: layer}
				byKey[key] = g
			}
			enclosing := codectx.Enclosing(lines, h.Line-1, ".php")
			g.Sites = append(g.Sites, Site{File: rel, Line: h.Line, Enclosing: enclosing})
			fileSet[rel] = true
			res.Sites++
		}
	}
	for range walkErrs {
		// best-effort scan; drain silently (same contract as sofia's grep)
	}

	res.Files = len(fileSet)
	for _, g := range byKey {
		res.Groups = append(res.Groups, *g)
	}
	sort.Slice(res.Groups, func(i, j int) bool {
		a, b := res.Groups[i], res.Groups[j]
		if a.Context != b.Context {
			return a.Context < b.Context
		}
		return a.Layer < b.Layer
	})
	return res, nil
}

func relTo(root, file string) string {
	if r, err := filepath.Rel(root, file); err == nil {
		return filepath.ToSlash(r)
	}
	return filepath.ToSlash(file)
}

// deriveLoc maps a path to (context, layer):
//
//	src/Context/<Ctx>/<Layer>/...        → (Ctx, Layer)
//	src/<Top>/<Sub>/...  (SharedKernel…) → (Top, Sub)
func deriveLoc(rel string) (string, string) {
	parts := strings.Split(rel, "/")
	if len(parts) > 0 && parts[0] == "src" {
		parts = parts[1:] // normalise absolute and src-relative paths alike
	}
	for i, p := range parts {
		if p == "Context" && i+1 < len(parts) {
			layer := ""
			if i+2 < len(parts) {
				layer = parts[i+2]
			}
			return parts[i+1], layer
		}
	}
	// non-Context top-level (SharedKernel/Domain/…): <Top>/<Sub>.
	switch len(parts) {
	case 0:
		return "", ""
	case 1:
		return parts[0], ""
	default:
		return parts[0], parts[1]
	}
}

var defKeywords = []string{"class", "interface", "enum", "trait"}

// isDefinition reports whether the line declares the symbol
// (class/interface/enum/trait <Symbol>).
func isDefinition(text, sym string) bool {
	for _, kw := range defKeywords {
		needle := kw + " " + sym
		i := strings.Index(text, needle)
		if i < 0 {
			continue
		}
		end := i + len(needle)
		if end >= len(text) || !isIdentByte(text[end]) {
			return true
		}
	}
	return false
}

func isIdentByte(b byte) bool {
	return b == '_' ||
		(b >= 'a' && b <= 'z') ||
		(b >= 'A' && b <= 'Z') ||
		(b >= '0' && b <= '9')
}
