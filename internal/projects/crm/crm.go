// Package crm holds shared helpers for crm-specific tools — the project
// root resolution. crm is a Symfony 8 + Doctrine ORM 3 codebase
// (vertical-slice architecture under src/<Context>/), so its tools read
// Doctrine attributes and Symfony config rather than the raw MySQL
// conventions xcraft uses.
package crm

import (
	"fmt"
	"os"
	"path/filepath"
)

// ResolveRoot returns the crm project root. Resolution order, most to least
// specific:
//
//  1. --root flag — explicit, always wins.
//  2. $SOFIA_PROJECT_ROOT — the session binding stamped by the host
//     (or the sf launcher), ties every call to a session's checkout
//     regardless of where the process cd's.
//  3. working directory — walk up to composer.json (operate where you stand).
//  4. else an error pointing at --root / SOFIA_PROJECT_ROOT.
func ResolveRoot(flagValue string) (string, error) {
	if flagValue != "" {
		abs, err := filepath.Abs(flagValue)
		if err != nil {
			return "", err
		}
		if err := validateRoot(abs); err != nil {
			return "", err
		}
		return abs, nil
	}
	// Session binding: the host/launcher stamps SOFIA_PROJECT_ROOT=<session dir>.
	if v := os.Getenv("SOFIA_PROJECT_ROOT"); v != "" {
		if err := validateRoot(v); err == nil {
			return v, nil
		}
	}
	// Otherwise infer the root from the working directory: a plain
	// `sf pfranken <tool>` just works from inside any checkout.
	if v := detectRoot(); v != "" {
		return v, nil
	}
	return "", fmt.Errorf("no pfranken project root: pass --root or run inside a project (composer.json)")
}

// detectRoot walks up from the current directory looking for a composer.json
// (the crm project root marker). Returns "" if none is found.
func detectRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for i := 0; i < 12; i++ {
		if st, err := os.Stat(filepath.Join(dir, "composer.json")); err == nil && !st.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

func validateRoot(p string) error {
	st, err := os.Stat(p)
	if err != nil {
		return err
	}
	if !st.IsDir() {
		return fmt.Errorf("%s is not a directory", p)
	}
	// A crm root is marked by composer.json — the same marker detectRoot uses.
	// Without this, a stray SOFIA_PROJECT_ROOT (e.g. a parent sofia session
	// leaking into a child/fork) would be trusted blindly and crm tools would
	// silently target the wrong tree instead of falling through to the cwd.
	if m, err := os.Stat(filepath.Join(p, "composer.json")); err != nil || m.IsDir() {
		return fmt.Errorf("%s is not a crm project (no composer.json)", p)
	}
	return nil
}
