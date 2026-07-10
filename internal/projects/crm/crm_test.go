package crm

import (
	"os"
	"path/filepath"
	"testing"
)

// mustComposer marks dir as a crm root by writing a composer.json.
func mustComposer(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "composer.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDetectRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "composer.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "src", "Context", "Sales", "Features")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	// from a deep subdir, detectRoot walks up to the composer.json dir
	t.Chdir(sub)
	got := detectRoot()
	want, _ := filepath.EvalSymlinks(root)
	gotResolved, _ := filepath.EvalSymlinks(got)
	if gotResolved != want {
		t.Errorf("detectRoot() = %q, want %q", got, root)
	}
}

func TestDetectRootNone(t *testing.T) {
	// a dir with no composer.json up to / yields ""
	dir := t.TempDir()
	t.Chdir(dir)
	if got := detectRoot(); got != "" {
		// tolerate the rare case where an ancestor temp dir has a composer.json
		if _, err := os.Stat(filepath.Join(got, "composer.json")); err != nil {
			t.Errorf("detectRoot() = %q, want empty", got)
		}
	}
}

func TestResolveRootFlagWins(t *testing.T) {
	dir := t.TempDir() // a valid crm root (has composer.json)
	mustComposer(t, dir)
	t.Setenv("SOFIA_PROJECT_ROOT", t.TempDir()) // must be ignored: flag wins
	want, _ := filepath.EvalSymlinks(dir)

	got, err := ResolveRoot(dir)
	gotResolved, _ := filepath.EvalSymlinks(got)
	if err != nil || gotResolved != want {
		t.Errorf("ResolveRoot(flag) = %q, %v; want %q", got, err, dir)
	}
}

// In a launched session the host stamps SOFIA_PROJECT_ROOT; it must win over
// the cwd so a fork/worktree session targets its own checkout.
func TestResolveRootSessionBindingBeatsCwd(t *testing.T) {
	session := t.TempDir()
	mustComposer(t, session) // a real crm checkout
	t.Setenv("SOFIA_PROJECT_ROOT", session)
	// cwd is somewhere without composer.json, so detectRoot can't interfere.
	t.Chdir(t.TempDir())

	got, err := ResolveRoot("")
	if err != nil || got != session {
		t.Errorf("ResolveRoot() = %q, %v; want session binding %q", got, err, session)
	}
}

// Outside a launched session, the working directory (composer.json) resolves
// the root — operate where you stand.
func TestResolveRootCwd(t *testing.T) {
	t.Setenv("SOFIA_PROJECT_ROOT", "") // no session binding

	cwd := t.TempDir()
	mustComposer(t, cwd)
	t.Chdir(cwd)

	got, err := ResolveRoot("")
	want, _ := filepath.EvalSymlinks(cwd)
	gotResolved, _ := filepath.EvalSymlinks(got)
	if err != nil || gotResolved != want {
		t.Errorf("ResolveRoot() = %q, %v; want cwd %q", got, err, cwd)
	}
}

// A SOFIA_PROJECT_ROOT that isn't a crm checkout (e.g. a parent sofia session
// leaking into a child) must NOT be trusted: resolution falls through to the
// cwd. Regression for the silent grep-fallback that crippled the sf arm in the
// fork A/B.
func TestResolveRootBogusSessionBindingFallsToCwd(t *testing.T) {
	t.Setenv("SOFIA_PROJECT_ROOT", t.TempDir()) // set, but not a crm root (no composer.json)

	cwd := t.TempDir()
	mustComposer(t, cwd) // the real checkout we're standing in
	t.Chdir(cwd)

	got, err := ResolveRoot("")
	want, _ := filepath.EvalSymlinks(cwd)
	gotResolved, _ := filepath.EvalSymlinks(got)
	if err != nil || gotResolved != want {
		t.Errorf("ResolveRoot() = %q, %v; want cwd %q (bogus binding ignored)", got, err, cwd)
	}
}

// With no flag, no session binding, and no composer.json up to the root,
// ResolveRoot must return a clear, actionable error instead of prompting.
func TestResolveRootNoneFoundErrors(t *testing.T) {
	t.Setenv("SOFIA_PROJECT_ROOT", "")
	t.Chdir(t.TempDir())

	if got, err := ResolveRoot(""); err == nil {
		t.Fatalf("ResolveRoot() = %q, nil; want error", got)
	}
}
