package usages

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCollect(t *testing.T) {
	root := t.TempDir()
	write(t, root, "composer.json", "{}")
	write(t, root, "src/Context/Sales/Entity/Deal.php",
		"<?php\nnamespace App\\Context\\Sales\\Entity;\nfinal class Deal\n{\n}\n")
	write(t, root, "src/Context/Sales/Features/CloseDeal/Application/CloseDealHandler.php",
		"<?php\nuse App\\Context\\Sales\\Entity\\Deal;\nfinal class CloseDealHandler\n{\n    public function __invoke(Deal $deal): void\n    {\n    }\n}\n")
	write(t, root, "src/Context/Telephony/Entity/Call.php",
		"<?php\n// a Call may belong to a Deal\nfinal class Call\n{\n}\n")
	// decoy: word-bound search must NOT match "DealRepository".
	write(t, root, "src/Context/Sales/Repository/DealRepository.php",
		"<?php\nfinal class DealRepository\n{\n}\n")

	res, err := Collect(Options{Root: root, Symbol: "Deal"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Symbol != "Deal" {
		t.Errorf("symbol = %q", res.Symbol)
	}
	if !strings.HasSuffix(res.Definition, "Sales/Entity/Deal.php") {
		t.Errorf("definition = %q, want …Sales/Entity/Deal.php", res.Definition)
	}
	if res.Files < 3 {
		t.Errorf("files = %d, want ≥3", res.Files)
	}
	groups := map[string]bool{}
	for _, g := range res.Groups {
		groups[g.Context+"/"+g.Layer] = true
		for _, s := range g.Sites {
			if strings.Contains(s.File, "DealRepository") {
				t.Errorf("word-bound failed: matched %s", s.File)
			}
		}
	}
	for _, want := range []string{"Sales/Entity", "Sales/Features", "Telephony/Entity"} {
		if !groups[want] {
			t.Errorf("missing group %q (have %v)", want, groups)
		}
	}
}

func TestCollectEmptySymbol(t *testing.T) {
	if _, err := Collect(Options{Root: t.TempDir(), Symbol: "  "}); err == nil {
		t.Error("expected error for empty symbol")
	}
}

func TestDeriveLoc(t *testing.T) {
	cases := []struct{ rel, ctx, layer string }{
		{"Context/Sales/Entity/Deal.php", "Sales", "Entity"},
		{"Context/Sales/Features/CloseDeal/Application/H.php", "Sales", "Features"},
		{"SharedKernel/Domain/ValueObject/PhoneNumber.php", "SharedKernel", "Domain"},
	}
	for _, c := range cases {
		ctx, layer := deriveLoc(c.rel)
		if ctx != c.ctx || layer != c.layer {
			t.Errorf("deriveLoc(%q) = (%q,%q), want (%q,%q)", c.rel, ctx, layer, c.ctx, c.layer)
		}
	}
}
