package usages

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/sofia-ctx/sofia/pkg/toon"
)

func label(g Group) string {
	if g.Layer == "" {
		return g.Context
	}
	return g.Context + "/" + g.Layer
}

func capSites(sites []Site, maxPerGroup int) ([]Site, int) {
	if maxPerGroup > 0 && len(sites) > maxPerGroup {
		return sites[:maxPerGroup], len(sites) - maxPerGroup
	}
	return sites, 0
}

func renderTOON(w io.Writer, r *Result, maxPerGroup int) {
	fmt.Fprintf(w, "usages: %s\n", r.Symbol)
	if r.Definition != "" {
		fmt.Fprintf(w, "defined: %s\n", r.Definition)
	}
	fmt.Fprintf(w, "totals: files=%d, sites=%d, groups=%d\n", r.Files, r.Sites, len(r.Groups))
	for _, g := range r.Groups {
		shown, extra := capSites(g.Sites, maxPerGroup)
		fmt.Fprintf(w, "%s[%d]{file,line,in}:\n", label(g), len(g.Sites))
		for _, s := range shown {
			fmt.Fprintf(w, "%s%s,%d,%s\n", toon.Indent, toon.Scalar(s.File), s.Line, toon.Scalar(s.Enclosing))
		}
		if extra > 0 {
			fmt.Fprintf(w, "%s# +%d more (--max-per-group 0)\n", toon.Indent, extra)
		}
	}
}

func renderMarkdown(w io.Writer, r *Result, maxPerGroup int) {
	fmt.Fprintf(w, "# usages `%s`\n\n", r.Symbol)
	if r.Definition != "" {
		fmt.Fprintf(w, "defined: `%s`\n\n", r.Definition)
	}
	fmt.Fprintf(w, "files %d · sites %d · groups %d\n", r.Files, r.Sites, len(r.Groups))
	for _, g := range r.Groups {
		shown, extra := capSites(g.Sites, maxPerGroup)
		fmt.Fprintf(w, "\n## %s (%d)\n", label(g), len(g.Sites))
		for _, s := range shown {
			in := ""
			if s.Enclosing != "" {
				in = " — `" + s.Enclosing + "`"
			}
			fmt.Fprintf(w, "- `%s:%d`%s\n", s.File, s.Line, in)
		}
		if extra > 0 {
			fmt.Fprintf(w, "- _+%d more_\n", extra)
		}
	}
}

func renderJSON(w io.Writer, r *Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(r)
}
