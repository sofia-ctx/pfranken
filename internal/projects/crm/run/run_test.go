package run

import (
	"strings"
	"testing"
)

func TestIsNoise(t *testing.T) {
	noise := []string{
		"PHP Warning: Module \"redis\" is already loaded in Unknown on line 0",
		"[debug] Notified event \"kernel.request\"",
		"  [info] User Deprecated: ...",
	}
	keep := []string{
		"Cache for the \"dev\" environment was successfully cleared.",
		"[error] something broke",
		"There were 2 failures:",
		"",
	}
	for _, l := range noise {
		if !isNoise(l) {
			t.Errorf("expected noise: %q", l)
		}
	}
	for _, l := range keep {
		if isNoise(l) {
			t.Errorf("expected kept: %q", l)
		}
	}
}

func TestHostMode(t *testing.T) {
	if !hostMode(Options{Args: []string{"make", "check"}}) {
		t.Error("make → host mode")
	}
	if !hostMode(Options{Host: true, Args: []string{"bin/console", "x"}}) {
		t.Error("--host → host mode")
	}
	if hostMode(Options{Args: []string{"bin/console", "cache:clear"}}) {
		t.Error("bin/console → container mode (not host)")
	}
}

func TestFilterNoise(t *testing.T) {
	in := strings.Join([]string{
		"Module x already loaded",
		"[debug] boot",
		"Migrated 3 versions",
		"[info] done",
		"OK (5 tests)",
	}, "\n")

	got := filterNoise(in)
	if strings.Contains(got, "already loaded") || strings.Contains(got, "[debug]") || strings.Contains(got, "[info]") {
		t.Errorf("noise survived: %q", got)
	}
	if !strings.Contains(got, "Migrated 3 versions") || !strings.Contains(got, "OK (5 tests)") {
		t.Errorf("real output dropped: %q", got)
	}
}

func TestTailLines(t *testing.T) {
	in := "a\nb\nc\nd\ne"
	if got := tailLines(in, 0); got != in {
		t.Errorf("tail=0 should keep all, got %q", got)
	}
	if got := tailLines(in, 99); got != in {
		t.Errorf("tail>len should keep all, got %q", got)
	}
	if got := tailLines(in, 2); got != "d\ne" {
		t.Errorf("tail=2 = %q, want last two", got)
	}
}

func TestHeadTail(t *testing.T) {
	// short output (<= head+tail) is returned unchanged
	short := "a\nb\nc"
	if got := headTail(short, 2, 2); got != short {
		t.Errorf("short output changed: %q", got)
	}

	var lines []string
	for i := 0; i < 100; i++ {
		lines = append(lines, "L"+string(rune('a'+i%26)))
	}
	lines[0] = "FATAL: top message"
	lines[99] = "FAILURES!"
	got := headTail(strings.Join(lines, "\n"), 15, 40)
	if !strings.HasPrefix(got, "FATAL: top message\n") {
		t.Errorf("first line lost: %q", got[:40])
	}
	if !strings.HasSuffix(got, "\nFAILURES!") {
		t.Errorf("last line lost: %q", got)
	}
	if !strings.Contains(got, "… +45 lines (--raw) …") { // 100-15-40 = 45
		t.Errorf("omission marker wrong: %q", got)
	}
}

func TestHasFailure(t *testing.T) {
	fail := []string{"There were 2 failures:", "Fatal error: ...", "Uncaught Exception", "not ok 3 - x"}
	clean := []string{"OK (5 tests, 9 assertions)", "Deprecation: foo is deprecated", "Cache cleared"}
	for _, s := range fail {
		if !hasFailure(s) {
			t.Errorf("expected failure: %q", s)
		}
	}
	for _, s := range clean {
		if hasFailure(s) {
			t.Errorf("expected no failure: %q", s)
		}
	}
}

func TestCountNotices(t *testing.T) {
	out := strings.Join([]string{
		"Running tests",
		"PHP Deprecated: x",
		"User Deprecated: y",
		"Warning: z",
		"OK (5 tests)",
	}, "\n")
	if got := countNotices(out); got != 3 {
		t.Errorf("countNotices = %d, want 3", got)
	}
}

func TestIsClean(t *testing.T) {
	cases := []struct {
		name   string
		out    string
		runErr error
		want   bool
	}{
		{"phpstan OK despite 'error' in body", "Note: No errors\n [OK] No errors", nil, true},
		{"phpunit OK with deprecations", "PHP Deprecated: x\nOK (412 tests, 1289 assertions)", nil, true},
		{"phpunit OK,but risky", "OK, but incomplete, skipped, or risky tests!", nil, true},
		{"non-zero exit", "OK (5 tests)", errStub{}, false},
		{"FAILURES tail", "1) Test failed\nFAILURES!", nil, false},
		{"phpstan ERROR tail", "[ERROR] Found 3 errors", nil, false},
		{"error in body, no recognised tail", "Fatal error: boom\nSome trailing line", nil, false},
		{"plain success", "Cache cleared", nil, true},
	}
	for _, c := range cases {
		if got := isClean(c.out, c.runErr); got != c.want {
			t.Errorf("%s: isClean = %v, want %v", c.name, got, c.want)
		}
	}
}

type errStub struct{}

func (errStub) Error() string { return "exit status 1" }

func TestSummarize(t *testing.T) {
	got := summarize([]string{"./vendor/bin/phpunit"},
		"PHP Deprecated: a\nUser Deprecated: b\nOK (412 tests, 1289 assertions)")
	if !strings.HasPrefix(got, "✓ ./vendor/bin/phpunit\n") {
		t.Errorf("missing command line: %q", got)
	}
	if !strings.Contains(got, "OK (412 tests, 1289 assertions)") {
		t.Errorf("missing summary line: %q", got)
	}
	if !strings.Contains(got, "+2 deprecations (--raw)") {
		t.Errorf("missing notice count: %q", got)
	}

	// no notices, no last line beyond the command
	if got := summarize([]string{"bin/console", "cache:clear"}, ""); got != "✓ bin/console cache:clear" {
		t.Errorf("empty output = %q", got)
	}
}
