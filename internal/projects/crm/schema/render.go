package schema

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/sofia-ctx/sofia/pkg/toon"
)

const ind = toon.Indent

// fieldType renders a Doctrine type with an optional length, e.g.
// "string(180)".
func fieldType(f Field) string {
	if f.Length > 0 {
		return fmt.Sprintf("%s(%d)", f.Type, f.Length)
	}
	return f.Type
}

func renderTOON(w io.Writer, sc *Schema) {
	pk := strings.Join(sc.Primary, "+")
	fmt.Fprintf(w, "%s{table=%s,pk=%s,fields=%d}:\n",
		toon.Scalar(sc.Class), toon.Scalar(sc.Table), toon.Scalar(pk), len(sc.Fields))

	fmt.Fprintf(w, "%sfields[%d]{name,column,type,nullable,unique,pk}:\n", ind, len(sc.Fields))
	for _, f := range sc.Fields {
		fmt.Fprintf(w, "%s%s%s,%s,%s,%s,%s,%s\n", ind, ind,
			toon.Scalar(f.Name), toon.Scalar(f.Column), toon.Scalar(fieldType(f)),
			yn(f.Nullable), yn(f.Unique), yn(f.PK))
	}

	if len(sc.Uniques) > 0 {
		fmt.Fprintf(w, "%suniques[%d]{name,columns}:\n", ind, len(sc.Uniques))
		for _, u := range sc.Uniques {
			fmt.Fprintf(w, "%s%s%s,%s\n", ind, ind, toon.Scalar(u.Name), toon.Scalar(strings.Join(u.Columns, "+")))
		}
	}
	if len(sc.Relations) > 0 {
		fmt.Fprintf(w, "%srelations[%d]{field,kind,target}:\n", ind, len(sc.Relations))
		for _, r := range sc.Relations {
			fmt.Fprintf(w, "%s%s%s,%s,%s\n", ind, ind, toon.Scalar(r.Field), toon.Scalar(r.Kind), toon.Scalar(r.Target))
		}
	}
}

func renderMarkdown(w io.Writer, sc *Schema) {
	fmt.Fprintf(w, "# %s\n\n", sc.Table)
	fmt.Fprintf(w, "- entity: %s\n", sc.Entity)
	if len(sc.Primary) > 0 {
		fmt.Fprintf(w, "- primary: %s\n", strings.Join(sc.Primary, ", "))
	}
	fmt.Fprintf(w, "\n## fields (%d)\n\n", len(sc.Fields))
	for _, f := range sc.Fields {
		var tags []string
		if f.PK {
			tags = append(tags, "pk")
		}
		if f.Unique {
			tags = append(tags, "unique")
		}
		if f.Nullable {
			tags = append(tags, "nullable")
		}
		suffix := ""
		if len(tags) > 0 {
			suffix = " (" + strings.Join(tags, ", ") + ")"
		}
		fmt.Fprintf(w, "- `%s` %s%s\n", f.Column, fieldType(f), suffix)
	}
	if len(sc.Uniques) > 0 {
		fmt.Fprintln(w, "\n## unique constraints")
		for _, u := range sc.Uniques {
			fmt.Fprintf(w, "- %s: %s\n", u.Name, strings.Join(u.Columns, ", "))
		}
	}
	if len(sc.Relations) > 0 {
		fmt.Fprintln(w, "\n## relations")
		for _, r := range sc.Relations {
			fmt.Fprintf(w, "- `%s` %s → %s\n", r.Field, r.Kind, r.Target)
		}
	}
}

// notFoundResult is the JSON shape for an unknown entity name: the miss, the
// nearest suggestion (if any), and the full catalog for one-turn correction.
type notFoundResult struct {
	NotFound   string       `json:"not_found"`
	Suggestion string       `json:"suggestion,omitempty"`
	Entities   []EntityInfo `json:"entities"`
}

func renderJSON(w io.Writer, sc *Schema) error { return renderJSONValue(w, sc) }

func renderJSONValue(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// renderEntityList renders the entity catalog (`--list`) as a flat TOON table.
func renderEntityList(w io.Writer, infos []EntityInfo) {
	fmt.Fprintf(w, "entities[%d]{class,table,fields,path}:\n", len(infos))
	for _, e := range infos {
		fmt.Fprintf(w, "%s%s,%s,%d,%s\n", ind,
			toon.Scalar(e.Class), toon.Scalar(e.Table), e.Fields, toon.Scalar(e.Path))
	}
}

func renderEntityListMarkdown(w io.Writer, infos []EntityInfo) {
	fmt.Fprintf(w, "# entities (%d)\n\n", len(infos))
	for _, e := range infos {
		fmt.Fprintf(w, "- **%s** — `%s` (%d fields) — %s\n", e.Class, e.Table, e.Fields, e.Path)
	}
}

func yn(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
