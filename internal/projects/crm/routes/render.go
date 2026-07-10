package routes

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/sofia-ctx/sofia/pkg/toon"
)

func renderTOON(w io.Writer, routes []Route) {
	fmt.Fprintf(w, "routes[%d]{methods,path,name,firewall,access,roles,controller}:\n", len(routes))
	for _, r := range routes {
		fmt.Fprintf(w, "%s%s,%s,%s,%s,%s,%s,%s\n", toon.Indent,
			toon.Scalar(strings.Join(r.Methods, "|")),
			toon.Scalar(r.Path),
			toon.Scalar(r.Name),
			toon.Scalar(r.Firewall),
			toon.Scalar(r.Access),
			toon.Scalar(strings.Join(r.Roles, "+")),
			toon.Scalar(r.Controller),
		)
	}
}

func renderMarkdown(w io.Writer, routes []Route) {
	fmt.Fprintf(w, "# Routes (%d)\n\n", len(routes))
	fmt.Fprintln(w, "| Methods | Path | Name | Firewall | Access | Roles | Controller |")
	fmt.Fprintln(w, "| --- | --- | --- | --- | --- | --- | --- |")
	for _, r := range routes {
		fmt.Fprintf(w, "| %s | `%s` | %s | %s | %s | %s | %s |\n",
			strings.Join(r.Methods, "|"), r.Path, r.Name,
			r.Firewall, r.Access, strings.Join(r.Roles, ", "), r.Controller)
	}
}

func renderJSON(w io.Writer, routes []Route) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(routes)
}
