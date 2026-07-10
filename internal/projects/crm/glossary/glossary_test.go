package glossary

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCollect(t *testing.T) {
	root := t.TempDir()
	sales := filepath.Join(root, "src", "Context", "Sales")

	write(t, filepath.Join(sales, "Entity", "Deal.php"), `<?php
namespace App\Sales\Entity;
use Doctrine\ORM\Mapping as ORM;
#[ORM\Entity] class Deal {}`)
	write(t, filepath.Join(sales, "Entity", "CallOutcome.php"), `<?php
namespace App\Sales\Entity;
enum CallOutcome: string { case Won = 'won'; case Lost = 'lost'; }`)
	write(t, filepath.Join(sales, "Domain", "DealClaimedEvent.php"), `<?php
namespace App\Sales\Domain;
final class DealClaimedEvent {}`)
	// a plain class — must not be classified
	write(t, filepath.Join(sales, "Service", "DealService.php"), `<?php
namespace App\Sales\Service;
class DealService { public function f(): void {} }`)

	ctxs, err := Collect(root)
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(ctxs) != 1 || ctxs[0].Name != "Sales" {
		t.Fatalf("contexts = %+v, want [Sales]", ctxs)
	}
	c := ctxs[0]
	if len(c.Entities) != 1 || c.Entities[0] != "Deal" {
		t.Errorf("entities = %v, want [Deal]", c.Entities)
	}
	if len(c.Enums) != 1 || c.Enums[0] != "CallOutcome" {
		t.Errorf("enums = %v, want [CallOutcome]", c.Enums)
	}
	if len(c.Events) != 1 || c.Events[0] != "DealClaimedEvent" {
		t.Errorf("events = %v, want [DealClaimedEvent]", c.Events)
	}
}
