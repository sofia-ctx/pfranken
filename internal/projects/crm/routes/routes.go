// Package routes implements `sf pfranken routes` — an offline map of the HTTP
// API surface, sourced from #[Route] attributes on controllers joined with
// the #[IsGranted] roles that protect them. No container, no debug:router,
// no noise. See docs/economy/crm-routes.md.
package routes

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
	Filter string // optional substring match on path/name/controller
	Format string
}

// Route is one HTTP endpoint.
type Route struct {
	Methods    []string `json:"methods"`
	Path       string   `json:"path"`
	Name       string   `json:"name"`
	Roles      []string `json:"roles,omitempty"`    // from #[IsGranted]
	Firewall   string   `json:"firewall,omitempty"` // from security.yaml firewalls
	Access     string   `json:"access,omitempty"`   // access_control: public / role / authenticated
	Controller string   `json:"controller"`
	Action     string   `json:"action,omitempty"` // method name when not __invoke
	File       string   `json:"file"`
}

// Run collects routes under the project root and renders them.
func Run(opts Options, w io.Writer) error {
	tracker := calllog.Start("crm.routes", []string{"--format=" + opts.Format, opts.Filter})

	all, err := Collect(opts.Root)
	if err != nil {
		tracker.Finish(err)
		return err
	}
	// Annotate with firewall + access_control from security.yaml (best-effort).
	if sec, secErr := LoadSecurity(opts.Root); secErr == nil && sec != nil {
		for i := range all {
			all[i].Firewall, all[i].Access = sec.Classify(all[i].Path)
		}
	}
	routes := filter(all, opts.Filter)
	tracker.SetSummary(map[string]any{"routes": len(routes), "scanned": len(all)})

	cw := &calllog.Counter{W: w}
	var renderErr error
	switch opts.Format {
	case "", "toon":
		renderTOON(cw, routes)
	case "md":
		renderMarkdown(cw, routes)
	case "json":
		renderErr = renderJSON(cw, routes)
	default:
		renderErr = fmt.Errorf("unknown format %q (use toon|md|json)", opts.Format)
	}
	tracker.RecordOutput(cw)
	tracker.Finish(renderErr)
	return renderErr
}

// Collect scans the project for controllers carrying #[Route] attributes
// and returns every declared route, sorted by path then method.
func Collect(root string) ([]Route, error) {
	scanRoot := filepath.Join(root, "src")
	if !dirExists(scanRoot) {
		scanRoot = root
	}
	var out []Route
	err := filepath.WalkDir(scanRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case "vendor", "node_modules", "var", ".git", "tests", "migrations":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".php") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), "#[Route") {
			return nil
		}
		sym, err := php.Read(path)
		if err != nil {
			return nil
		}
		out = append(out, fromSymbol(sym)...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return strings.Join(out[i].Methods, ",") < strings.Join(out[j].Methods, ",")
	})
	return out, nil
}

// fromSymbol extracts the routes a single controller class declares. A
// class-level #[Route] contributes a path prefix; class-level #[IsGranted]
// roles apply to every action.
func fromSymbol(sym *php.Symbol) []Route {
	classRoles := rolesFrom(sym.Attributes)
	prefix := ""
	if r, ok := findAttr(sym.Attributes, `\Route`); ok {
		prefix = routePath(r)
	}
	var out []Route
	for _, m := range sym.Methods {
		r, ok := findAttr(m.Attrs, `\Route`)
		if !ok {
			continue
		}
		action := m.Name
		if action == "__invoke" {
			action = ""
		}
		methods := parseArray(get(r, "methods"))
		if len(methods) == 0 {
			methods = []string{"*"}
		}
		out = append(out, Route{
			Methods:    methods,
			Path:       prefix + routePath(r),
			Name:       get(r, "name"),
			Roles:      mergeRoles(classRoles, rolesFrom(m.Attrs)),
			Controller: lastSeg(sym.FQCN),
			Action:     action,
			File:       sym.File,
		})
	}
	return out
}

// routePath returns the route's path: the named `path` arg, else the first
// positional argument.
func routePath(a php.Attr) string {
	if v, ok := a.Get("path"); ok {
		return v
	}
	for _, arg := range a.Args {
		if arg.Name == "" {
			return arg.Value
		}
	}
	return ""
}

// rolesFrom collects roles from any #[IsGranted] attributes (positional or
// `attribute:`-named role string).
func rolesFrom(attrs []php.Attr) []string {
	var out []string
	for _, a := range attrs {
		if !endsWith(a.Name, `\IsGranted`) {
			continue
		}
		if v, ok := a.Get("attribute"); ok {
			out = append(out, v)
			continue
		}
		for _, arg := range a.Args {
			if arg.Name == "" && arg.Value != "" {
				out = append(out, arg.Value)
				break
			}
		}
	}
	return out
}

func mergeRoles(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range append(append([]string{}, a...), b...) {
		if r == "" || seen[r] {
			continue
		}
		seen[r] = true
		out = append(out, r)
	}
	return out
}

func filter(routes []Route, q string) []Route {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return routes
	}
	var out []Route
	for _, r := range routes {
		if strings.Contains(strings.ToLower(r.Path), q) ||
			strings.Contains(strings.ToLower(r.Name), q) ||
			strings.Contains(strings.ToLower(r.Controller), q) {
			out = append(out, r)
		}
	}
	return out
}

func get(a php.Attr, name string) string {
	v, _ := a.Get(name)
	return v
}

func findAttr(attrs []php.Attr, suffix string) (php.Attr, bool) {
	for _, a := range attrs {
		if endsWith(a.Name, suffix) {
			return a, true
		}
	}
	return php.Attr{}, false
}

func parseArray(s string) []string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func lastSeg(s string) string {
	if i := strings.LastIndexByte(s, '\\'); i >= 0 {
		return s[i+1:]
	}
	return s
}

func endsWith(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
