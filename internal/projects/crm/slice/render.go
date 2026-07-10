package slice

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/sofia-ctx/sofia/pkg/toon"
)

func renderTOON(w io.Writer, s *Slice) {
	fmt.Fprintf(w, "slice: %s\n", s.Feature)
	fmt.Fprintf(w, "context: %s\n", s.Context)

	if s.MsgName != "" {
		fmt.Fprintf(w, "%s: %s\n", s.MsgKind, s.MsgName)
		writeFields(w, s.MsgFields)
	}
	if s.Handler != "" {
		fmt.Fprintf(w, "handler: %s\n", s.Handler)
		if s.HandlerMsg != "" || s.HandlerResult != "" {
			fmt.Fprintf(w, "%sinvoke: %s -> %s\n", toon.Indent, s.HandlerMsg, s.HandlerResult)
		}
		if len(s.HandlerDeps) > 0 {
			fmt.Fprintf(w, "%sdeps: %s\n", toon.Indent, strings.Join(s.HandlerDeps, ", "))
		}
	}
	if s.Result != "" {
		fmt.Fprintf(w, "result: %s\n", s.Result)
		writeFields(w, s.ResultFields)
	}
	if s.Controller != "" {
		fmt.Fprintf(w, "http: %s %s\n", strings.Join(s.Methods, "|"), s.Path)
		fmt.Fprintf(w, "%scontroller: %s\n", toon.Indent, s.Controller)
		if len(s.Roles) > 0 {
			fmt.Fprintf(w, "%sroles: %s\n", toon.Indent, strings.Join(s.Roles, ", "))
		}
	}
	fmt.Fprintf(w, "files[%d]: %s\n", len(s.Files), strings.Join(s.Files, ", "))
	fmt.Fprintf(w, "test: %s\n", yesno(s.HasTest))
}

func writeFields(w io.Writer, fs []Field) {
	if len(fs) == 0 {
		return
	}
	fmt.Fprintf(w, "%sfields[%d]{name,type}:\n", toon.Indent, len(fs))
	for _, f := range fs {
		fmt.Fprintf(w, "%s%s%s,%s\n", toon.Indent, toon.Indent, toon.Scalar(f.Name), toon.Scalar(f.Type))
	}
}

func renderMarkdown(w io.Writer, s *Slice) {
	fmt.Fprintf(w, "# slice %s — %s\n\n", s.Feature, s.Context)
	if s.MsgName != "" {
		fmt.Fprintf(w, "**%s** `%s`", s.MsgKind, s.MsgName)
		if len(s.MsgFields) > 0 {
			fmt.Fprintf(w, ": %s", joinFields(s.MsgFields))
		}
		fmt.Fprintln(w)
	}
	if s.Handler != "" {
		fmt.Fprintf(w, "- **handler** `%s`: `%s -> %s`", s.Handler, s.HandlerMsg, s.HandlerResult)
		if len(s.HandlerDeps) > 0 {
			fmt.Fprintf(w, " (deps: %s)", strings.Join(s.HandlerDeps, ", "))
		}
		fmt.Fprintln(w)
	}
	if s.Result != "" {
		fmt.Fprintf(w, "- **result** `%s`: %s\n", s.Result, joinFields(s.ResultFields))
	}
	if s.Controller != "" {
		fmt.Fprintf(w, "- **http** `%s %s` (%s)", strings.Join(s.Methods, "|"), s.Path, s.Controller)
		if len(s.Roles) > 0 {
			fmt.Fprintf(w, " roles: %s", strings.Join(s.Roles, ", "))
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "- **files** (%d): %s\n", len(s.Files), strings.Join(s.Files, ", "))
	fmt.Fprintf(w, "- **test**: %s\n", yesno(s.HasTest))
}

func joinFields(fs []Field) string {
	parts := make([]string, len(fs))
	for i, f := range fs {
		parts[i] = f.Type + " " + f.Name
	}
	return strings.Join(parts, ", ")
}

func renderJSON(w io.Writer, s *Slice) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(s)
}

func yesno(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
