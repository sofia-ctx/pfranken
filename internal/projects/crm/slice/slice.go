// Package slice implements `sf pfranken slice` — a one-screen map of a vertical
// feature slice (CQRS over Messenger): the command/query and its fields, the
// handler (message → result + deps), the result DTO, the HTTP route + roles,
// the slice's files, and whether it has a test. Replaces reading the 5–6
// files of a feature folder to understand it.
package slice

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
	Input  string // feature name (CompleteTask) or Context/Feature
	Format string
}

type Field struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// Slice is the resolved map of one feature folder.
type Slice struct {
	Feature string `json:"feature"`
	Context string `json:"context"`
	Dir     string `json:"dir"`

	MsgKind   string  `json:"msg_kind,omitempty"` // command | query
	MsgName   string  `json:"msg_name,omitempty"`
	MsgFields []Field `json:"msg_fields,omitempty"`

	Handler       string   `json:"handler,omitempty"`
	HandlerMsg    string   `json:"handler_msg,omitempty"`
	HandlerResult string   `json:"handler_result,omitempty"`
	HandlerDeps   []string `json:"handler_deps,omitempty"`

	Result       string  `json:"result,omitempty"`
	ResultFields []Field `json:"result_fields,omitempty"`

	Controller string   `json:"controller,omitempty"`
	Methods    []string `json:"methods,omitempty"`
	Path       string   `json:"path,omitempty"`
	Roles      []string `json:"roles,omitempty"`

	Files   []string `json:"files"`
	HasTest bool     `json:"has_test"`
}

// Run builds the slice map and renders it.
func Run(opts Options, w io.Writer) error {
	tracker := calllog.Start("crm.slice", []string{"--format=" + opts.Format, opts.Input})
	s, err := Build(opts.Root, opts.Input)
	if err != nil {
		tracker.Finish(err)
		return err
	}
	tracker.SetSummary(map[string]any{"feature": s.Feature, "context": s.Context, "files": len(s.Files)})

	cw := &calllog.Counter{W: w}
	var renderErr error
	switch opts.Format {
	case "", "toon":
		renderTOON(cw, s)
	case "md":
		renderMarkdown(cw, s)
	case "json":
		renderErr = renderJSON(cw, s)
	default:
		renderErr = fmt.Errorf("unknown format %q (use toon|md|json)", opts.Format)
	}
	tracker.RecordOutput(cw)
	tracker.Finish(renderErr)
	return renderErr
}

// Build resolves the feature folder and summarises its parts via php.Read.
func Build(root, input string) (*Slice, error) {
	dir, context, feature, err := resolveFeature(root, input)
	if err != nil {
		return nil, err
	}
	s := &Slice{Feature: feature, Context: context, Dir: dir}

	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".php") {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		s.Files = append(s.Files, rel)
		base := d.Name()
		switch {
		case strings.HasSuffix(base, "Command.php"):
			fillMessage(s, path, "command")
		case strings.HasSuffix(base, "Query.php"):
			fillMessage(s, path, "query")
		case strings.HasSuffix(base, "Handler.php"):
			fillHandler(s, path)
		case strings.HasSuffix(base, "Result.php"):
			fillResult(s, path)
		case strings.HasSuffix(base, "Controller.php"):
			fillController(s, path)
		}
		return nil
	})
	sort.Strings(s.Files)
	s.HasTest = dirExists(filepath.Join(root, "tests", "Context", context, "Features", feature))
	return s, nil
}

func resolveFeature(root, input string) (dir, context, feature string, err error) {
	input = strings.Trim(strings.TrimSpace(input), "/")
	if input == "" {
		return "", "", "", fmt.Errorf("empty feature")
	}
	srcContext := filepath.Join(root, "src", "Context")
	if strings.Contains(input, "/") {
		parts := strings.SplitN(input, "/", 2)
		dir = filepath.Join(srcContext, parts[0], "Features", parts[1])
		if dirExists(dir) {
			return dir, parts[0], parts[1], nil
		}
		return "", "", "", fmt.Errorf("feature not found: %s", dir)
	}
	ctxs, _ := os.ReadDir(srcContext)
	for _, c := range ctxs {
		if !c.IsDir() {
			continue
		}
		if d := filepath.Join(srcContext, c.Name(), "Features", input); dirExists(d) {
			return d, c.Name(), input, nil
		}
	}
	return "", "", "", fmt.Errorf("feature %q not found under src/Context/*/Features/", input)
}

func fillMessage(s *Slice, path, kind string) {
	sym, err := php.Read(path)
	if err != nil {
		return
	}
	s.MsgKind, s.MsgName, s.MsgFields = kind, lastSeg(sym.FQCN), fields(sym)
}

func fillHandler(s *Slice, path string) {
	sym, err := php.Read(path)
	if err != nil {
		return
	}
	s.Handler = lastSeg(sym.FQCN)
	for _, m := range sym.Methods {
		if m.Name == "__invoke" {
			if len(m.Params) > 0 {
				s.HandlerMsg = shortType(m.Params[0].Type)
			}
			s.HandlerResult = shortType(m.ReturnType)
		}
	}
	for _, d := range sym.CtorDeps {
		s.HandlerDeps = append(s.HandlerDeps, shortType(d.Type))
	}
}

func fillResult(s *Slice, path string) {
	sym, err := php.Read(path)
	if err != nil {
		return
	}
	s.Result, s.ResultFields = lastSeg(sym.FQCN), fields(sym)
}

func fillController(s *Slice, path string) {
	sym, err := php.Read(path)
	if err != nil {
		return
	}
	s.Controller = lastSeg(sym.FQCN)
	s.Roles = rolesFrom(sym.Attributes)
	for _, m := range sym.Methods {
		s.Roles = append(s.Roles, rolesFrom(m.Attrs)...)
		if r, ok := findAttr(m.Attrs, `\Route`); ok {
			s.Path = routePath(r)
			s.Methods = parseArray(argValue(r, "methods"))
		}
	}
	s.Roles = dedup(s.Roles)
}

// fields prefers promoted constructor params (the common CQRS message/DTO
// shape), falling back to declared properties.
func fields(sym *php.Symbol) []Field {
	var out []Field
	if len(sym.CtorDeps) > 0 {
		for _, d := range sym.CtorDeps {
			out = append(out, Field{Name: d.Name, Type: shortType(d.Type)})
		}
		return out
	}
	for _, p := range sym.Properties {
		out = append(out, Field{Name: p.Name, Type: shortType(p.Type)})
	}
	return out
}

// --- small attribute/type helpers (kept local to avoid importing the
// routes command package) ---

func rolesFrom(attrs []php.Attr) []string {
	var out []string
	for _, a := range attrs {
		if !endsWith(a.Name, `\IsGranted`) {
			continue
		}
		if v, ok := a.Get("attribute"); ok {
			out = append(out, shortenRole(v))
			continue
		}
		for _, arg := range a.Args {
			if arg.Name == "" && arg.Value != "" {
				out = append(out, shortenRole(arg.Value))
				break
			}
		}
	}
	return out
}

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

func findAttr(attrs []php.Attr, suffix string) (php.Attr, bool) {
	for _, a := range attrs {
		if endsWith(a.Name, suffix) {
			return a, true
		}
	}
	return php.Attr{}, false
}

func argValue(a php.Attr, name string) string { v, _ := a.Get(name); return v }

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

// shortType strips namespace and keeps a leading `?`.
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

// shortenRole shortens `App\…\TaskVoter::WORK` to `TaskVoter::WORK`.
func shortenRole(r string) string {
	if i := strings.Index(r, "::"); i >= 0 {
		return lastSeg(r[:i]) + r[i:]
	}
	return lastSeg(r)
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

func dedup(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if x == "" || seen[x] {
			continue
		}
		seen[x] = true
		out = append(out, x)
	}
	return out
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
