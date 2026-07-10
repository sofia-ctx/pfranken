package glossary

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/sofia-ctx/sofia/pkg/toon"
)

func renderTOON(w io.Writer, ctxs []Context) {
	fmt.Fprintf(w, "contexts[%d]:\n", len(ctxs))
	for _, c := range ctxs {
		fmt.Fprintf(w, "%s%s:\n", toon.Indent, c.Name)
		line(w, "entities", c.Entities)
		line(w, "enums", c.Enums)
		line(w, "events", c.Events)
	}
}

func line(w io.Writer, label string, xs []string) {
	if len(xs) == 0 {
		return
	}
	fmt.Fprintf(w, "%s%s%s[%d]: %s\n", toon.Indent, toon.Indent, label, len(xs), strings.Join(xs, ", "))
}

func renderMarkdown(w io.Writer, ctxs []Context) {
	fmt.Fprintf(w, "# Glossary — %d contexts\n\n", len(ctxs))
	for _, c := range ctxs {
		fmt.Fprintf(w, "## %s\n", c.Name)
		if len(c.Entities) > 0 {
			fmt.Fprintf(w, "- **entities**: %s\n", strings.Join(c.Entities, ", "))
		}
		if len(c.Enums) > 0 {
			fmt.Fprintf(w, "- **enums**: %s\n", strings.Join(c.Enums, ", "))
		}
		if len(c.Events) > 0 {
			fmt.Fprintf(w, "- **events**: %s\n", strings.Join(c.Events, ", "))
		}
		fmt.Fprintln(w)
	}
}

func renderJSON(w io.Writer, ctxs []Context) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(ctxs)
}
