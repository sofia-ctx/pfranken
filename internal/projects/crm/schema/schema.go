// Package schema implements `sf pfranken schema` — an offline table schema view
// sourced from a Doctrine ORM entity's mapping attributes (#[ORM\Column],
// #[ORM\Table], #[ORM\Id], ...). No DB connection: the entity self-describes
// table/columns/types. Analogue of `sf xcraft schema`, but attribute-driven
// (ORM) instead of $_meta-driven (raw MySQL). See docs/economy/crm-schema.md.
package schema

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/sofia-ctx/pfranken/internal/calllog"
	"github.com/sofia-ctx/sofia/pkg/php"
	"github.com/sofia-ctx/sofia/pkg/strdist"
)

type Options struct {
	Root   string
	Input  string // entity class | FQCN | table name | path
	Format string
}

// Schema is the resolved mapping of one Doctrine entity.
type Schema struct {
	Entity    string     `json:"entity"` // FQCN
	Class     string     `json:"class"`  // short name
	Table     string     `json:"table"`
	File      string     `json:"file"`
	Primary   []string   `json:"primary"`
	Fields    []Field    `json:"fields"`
	Uniques   []Unique   `json:"uniques,omitempty"`
	Relations []Relation `json:"relations,omitempty"`
}

type Field struct {
	Name     string `json:"name"`   // PHP property name
	Column   string `json:"column"` // DB column
	Type     string `json:"type"`   // Doctrine type
	Length   int    `json:"length,omitempty"`
	Nullable bool   `json:"nullable"`
	Unique   bool   `json:"unique,omitempty"`
	PK       bool   `json:"pk,omitempty"`
}

type Unique struct {
	Name    string   `json:"name,omitempty"`
	Columns []string `json:"columns"`
}

type Relation struct {
	Field  string `json:"field"`
	Kind   string `json:"kind"`   // ManyToOne | OneToMany | OneToOne | ManyToMany
	Target string `json:"target"` // target entity (as written)
}

// relationKinds are the Doctrine association attribute short names.
var relationKinds = map[string]bool{
	"ManyToOne": true, "OneToMany": true, "OneToOne": true, "ManyToMany": true,
}

// Run resolves the input to an entity file, parses its mapping, and renders.
func Run(opts Options, w io.Writer) error {
	tracker := calllog.Start("crm.schema", []string{"--format=" + opts.Format, opts.Input})

	path, err := resolveEntity(opts.Root, opts.Input)
	if err != nil {
		var nf *notFoundError
		if errors.As(err, &nf) {
			// Unknown entity name, but the project does have entities: render
			// the catalog inline so the agent self-corrects in this same turn
			// instead of guessing more names (turn-elimination → cache_read).
			return renderNotFound(opts, nf.input, w, tracker)
		}
		tracker.Finish(err)
		return err
	}
	sym, err := php.Read(path)
	if err != nil {
		tracker.Finish(err)
		return err
	}
	sc, err := FromSymbol(sym)
	if err != nil {
		tracker.Finish(err)
		return err
	}

	tracker.SetSummary(map[string]any{
		"table":  sc.Table,
		"fields": len(sc.Fields),
		"pk":     strings.Join(sc.Primary, "+"),
	})

	cw := &calllog.Counter{W: w}
	var renderErr error
	switch opts.Format {
	case "", "toon":
		renderTOON(cw, sc)
	case "md":
		renderMarkdown(cw, sc)
	case "json":
		renderErr = renderJSON(cw, sc)
	default:
		renderErr = fmt.Errorf("unknown format %q (use toon|md|json)", opts.Format)
	}
	tracker.RecordOutput(cw)
	tracker.Finish(renderErr)
	return renderErr
}

// EntityInfo is one row of the entity catalog (`sf pfranken schema --list`).
type EntityInfo struct {
	Class  string `json:"class"`
	Table  string `json:"table"`
	Fields int    `json:"fields"`
	Path   string `json:"path"` // relative to root
}

// RunList enumerates Doctrine entities under the project root and renders a
// compact catalog (class, table, field count, path). It is the discovery entry
// point — `sf pfranken schema` with no argument or `--list` — so an agent learns the
// valid entity vocabulary in one call instead of guessing names and failing.
func RunList(opts Options, w io.Writer) error {
	tracker := calllog.Start("crm.schema", []string{"--format=" + opts.Format, "--list"})

	infos, scanRoot := collectEntities(opts.Root)
	if len(infos) == 0 {
		err := fmt.Errorf("no Doctrine entity found under %s; try: sf pfranken schema --root <project>", scanRoot)
		tracker.Finish(err)
		return err
	}

	tracker.SetSummary(map[string]any{"entities": len(infos)})

	cw := &calllog.Counter{W: w}
	var renderErr error
	switch opts.Format {
	case "", "toon":
		renderEntityList(cw, infos)
	case "md":
		renderEntityListMarkdown(cw, infos)
	case "json":
		renderErr = renderJSONValue(cw, infos)
	default:
		renderErr = fmt.Errorf("unknown format %q (use toon|md|json)", opts.Format)
	}
	tracker.RecordOutput(cw)
	tracker.Finish(renderErr)
	return renderErr
}

// collectEntities scans root for Doctrine entities and returns the confirmed
// catalog (sorted by class) plus the directory scanned. The byte prefilter
// (isEntitySource) is loose — a file merely mentioning ORM\Entity (a handler, a
// phpstan cache blob) passes — so each ref is parse-confirmed via FromSymbol,
// leaving only resolvable #[ORM\Entity] names. Shared by --list and the
// not-found path.
func collectEntities(root string) (infos []EntityInfo, scanRoot string) {
	refs, scanRoot := listEntities(root)
	infos = make([]EntityInfo, 0, len(refs))
	for _, r := range refs {
		sym, err := php.Read(r.Path)
		if err != nil {
			continue
		}
		sc, err := FromSymbol(sym)
		if err != nil {
			continue
		}
		infos = append(infos, EntityInfo{
			Class:  sc.Class,
			Table:  sc.Table,
			Fields: len(sc.Fields),
			Path:   relPath(root, r.Path),
		})
	}
	sort.Slice(infos, func(i, j int) bool { return infos[i].Class < infos[j].Class })
	return infos, scanRoot
}

// renderNotFound handles an unknown entity name by emitting the full entity
// catalog inline (the --list output) prefixed with a not-found / "did you mean"
// note, so the agent picks a valid name in the same turn rather than guessing.
// Graceful: the catalog is useful output, so this exits 0 (per the "non-zero
// only when there is no useful output" rule) and stamps summary.not_found so
// audits can tell graceful misses from hard errors.
func renderNotFound(opts Options, input string, w io.Writer, tracker *calllog.Tracker) error {
	infos, scanRoot := collectEntities(opts.Root)
	if len(infos) == 0 {
		err := fmt.Errorf("no Doctrine entity found under %s; try: sf pfranken schema --root <project>", scanRoot)
		tracker.Finish(err)
		return err
	}
	sugg, _ := strdist.Nearest(input, classNames(infos))

	cw := &calllog.Counter{W: w}
	var renderErr error
	switch opts.Format {
	case "", "toon":
		if sugg != "" {
			fmt.Fprintf(cw, "# entity %q not found; did you mean %q\n", input, sugg)
		} else {
			fmt.Fprintf(cw, "# entity %q not found; available entities:\n", input)
		}
		renderEntityList(cw, infos)
	case "md":
		if sugg != "" {
			fmt.Fprintf(cw, "**entity %q not found** — did you mean **%s**?\n\n", input, sugg)
		} else {
			fmt.Fprintf(cw, "**entity %q not found** — available entities:\n\n", input)
		}
		renderEntityListMarkdown(cw, infos)
	case "json":
		renderErr = renderJSONValue(cw, notFoundResult{NotFound: input, Suggestion: sugg, Entities: infos})
	default:
		renderErr = fmt.Errorf("unknown format %q (use toon|md|json)", opts.Format)
	}
	tracker.SetSummary(map[string]any{
		"not_found":  true,
		"input":      input,
		"suggestion": sugg,
		"entities":   len(infos),
	})
	tracker.RecordOutput(cw)
	tracker.Finish(renderErr)
	return renderErr
}

func classNames(infos []EntityInfo) []string {
	names := make([]string, len(infos))
	for i, e := range infos {
		names[i] = e.Class
	}
	return names
}

// relPath renders path relative to root when possible, else returns it as-is.
func relPath(root, path string) string {
	if rel, err := filepath.Rel(root, path); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return path
}

// FromSymbol interprets a parsed PHP class as a Doctrine entity. Returns an
// error if the class carries no #[ORM\Entity] attribute.
func FromSymbol(sym *php.Symbol) (*Schema, error) {
	if !hasAttr(sym.Attributes, `\Entity`) {
		return nil, fmt.Errorf("%s is not a Doctrine entity (no #[ORM\\Entity])", shortName(sym.FQCN))
	}
	sc := &Schema{
		Entity: sym.FQCN,
		Class:  shortName(sym.FQCN),
		File:   sym.File,
	}
	if tbl, ok := findAttr(sym.Attributes, `\Table`); ok {
		if name, ok := tbl.Get("name"); ok {
			sc.Table = name
		}
	}
	if sc.Table == "" {
		sc.Table = toSnake(sc.Class) // Symfony's underscore naming strategy
	}

	for _, a := range sym.Attributes {
		if endsWith(a.Name, `\UniqueConstraint`) {
			name, _ := a.Get("name")
			cols, _ := a.Get("columns")
			sc.Uniques = append(sc.Uniques, Unique{Name: name, Columns: parseArray(cols)})
		}
	}

	for _, p := range sym.Properties {
		if rel, ok := relationOf(p); ok {
			sc.Relations = append(sc.Relations, rel)
			continue
		}
		col, isCol := findAttr(p.Attributes, `\Column`)
		isID := hasAttr(p.Attributes, `\Id`)
		if !isCol && !isID {
			continue
		}
		f := Field{Name: p.Name, PK: isID}
		f.Column = p.Name
		if name, ok := col.Get("name"); ok && name != "" {
			f.Column = name
		} else {
			f.Column = toSnake(p.Name)
		}
		if t, ok := col.Get("type"); ok && t != "" {
			f.Type = dbType(t)
		} else {
			f.Type = inferType(p.Type)
		}
		if l, ok := col.Get("length"); ok {
			if n, err := strconv.Atoi(l); err == nil {
				f.Length = n
			}
		}
		f.Unique, _ = boolArg(col, "unique")
		f.Nullable, _ = boolArg(col, "nullable")
		if isID {
			sc.Primary = append(sc.Primary, f.Column)
		}
		sc.Fields = append(sc.Fields, f)
	}
	return sc, nil
}

func relationOf(p php.Property) (Relation, bool) {
	for _, a := range p.Attributes {
		short := lastSeg(a.Name)
		if !relationKinds[short] {
			continue
		}
		target, _ := a.Get("targetEntity")
		target = strings.TrimSuffix(target, "::class")
		if target == "" {
			target = p.Type
		}
		return Relation{Field: p.Name, Kind: short, Target: lastSeg(target)}, true
	}
	return Relation{}, false
}

// resolveEntity maps an input to a Doctrine entity file. Accepts a path, an
// entity class name (User / App\User\Entity\User), or a table name.
func resolveEntity(root, input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", fmt.Errorf("empty input")
	}
	if strings.HasSuffix(input, ".php") || strings.Contains(input, "/") {
		p := input
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, input)
		}
		if fileExists(p) {
			return p, nil
		}
		return "", fmt.Errorf("file not found: %s", p)
	}

	want := lastSeg(input) // class short name if an FQCN was passed
	refs, scanRoot := listEntities(root)
	if len(refs) == 0 {
		return "", fmt.Errorf("no Doctrine entity found under %s; try: sf pfranken schema --root <project>", scanRoot)
	}
	// class-name match wins.
	for _, r := range refs {
		if r.Class == want {
			return r.Path, nil
		}
	}
	// otherwise match by table name (requires parsing).
	for _, r := range refs {
		if sym, err := php.Read(r.Path); err == nil {
			if sc, err := FromSymbol(sym); err == nil && sc.Table == input {
				return r.Path, nil
			}
		}
	}
	return "", &notFoundError{input: input}
}

// entityRef is a cheap, parse-free reference to a Doctrine entity source: the
// short class name (from the filename) and its path.
type entityRef struct {
	Class string
	Path  string
}

// listEntities scans root (src/ if present, else root) for Doctrine entity
// sources, skipping vendor/var/tests/migrations and byte-prefiltering via
// isEntitySource. Parse-free: the class name comes from the filename. Returns
// the refs plus the directory actually scanned (for diagnostics).
func listEntities(root string) (refs []entityRef, scanRoot string) {
	scanRoot = filepath.Join(root, "src")
	if !dirExists(scanRoot) {
		scanRoot = root
	}
	_ = filepath.WalkDir(scanRoot, func(path string, d fs.DirEntry, err error) error {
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
		if err != nil || !isEntitySource(data) {
			return nil
		}
		refs = append(refs, entityRef{Class: strings.TrimSuffix(d.Name(), ".php"), Path: path})
		return nil
	})
	return refs, scanRoot
}

// notFoundError signals an unresolved entity NAME while the project does have
// entities. The caller (Run) renders the catalog inline for one-turn
// self-correction instead of surfacing a bare error the agent guesses past.
type notFoundError struct{ input string }

func (e *notFoundError) Error() string { return fmt.Sprintf("entity %q not found", e.input) }

// isEntitySource is a cheap byte-level prefilter: does the file declare a
// Doctrine entity? Avoids parsing every PHP file under src.
func isEntitySource(data []byte) bool {
	return strings.Contains(string(data), `ORM\Entity`)
}

// dbType maps a Doctrine `type:` argument value to a display type. Class
// constants like `UuidType::NAME` collapse to "uuid"; plain type strings
// ('json', 'string', ...) pass through.
func dbType(v string) string {
	if i := strings.Index(v, "::"); i >= 0 {
		left := lastSeg(v[:i])
		left = strings.TrimSuffix(left, "Type")
		return strings.ToLower(left)
	}
	return v
}

// inferType maps a PHP property type to the Doctrine type Doctrine would
// infer when `type:` is omitted. Best-effort; unknown classes return the
// short PHP type lowercased so the model still sees something concrete.
func inferType(phpType string) string {
	t := strings.TrimPrefix(phpType, "?")
	switch strings.ToLower(t) {
	case "string":
		return "string"
	case "int":
		return "integer"
	case "bool":
		return "boolean"
	case "float":
		return "float"
	case "array":
		return "json"
	case "":
		return "?"
	}
	switch lastSeg(t) {
	case "DateTimeImmutable":
		return "datetime_immutable"
	case "DateTime":
		return "datetime"
	case "DateInterval":
		return "dateinterval"
	}
	return strings.ToLower(lastSeg(t))
}

// boolArg reads a named arg as a bool ("true"/"false").
func boolArg(a php.Attr, name string) (bool, bool) {
	v, ok := a.Get(name)
	if !ok {
		return false, false
	}
	return v == "true", true
}

func hasAttr(attrs []php.Attr, suffix string) bool {
	_, ok := findAttr(attrs, suffix)
	return ok
}

func findAttr(attrs []php.Attr, suffix string) (php.Attr, bool) {
	for _, a := range attrs {
		if endsWith(a.Name, suffix) {
			return a, true
		}
	}
	return php.Attr{}, false
}

// parseArray turns the stringified array form "[a,b]" into a slice.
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

// toSnake converts CamelCase / PascalCase to snake_case (Symfony's default
// underscore naming strategy for tables and columns).
func toSnake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r - 'A' + 'a')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func shortName(fqcn string) string { return lastSeg(fqcn) }

func lastSeg(s string) string {
	if i := strings.LastIndexByte(s, '\\'); i >= 0 {
		return s[i+1:]
	}
	return s
}

func endsWith(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
