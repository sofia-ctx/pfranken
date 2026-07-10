package messages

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
	src := filepath.Join(root, "src")

	write(t, filepath.Join(src, "Sales/Features/CompleteTask/CompleteTaskHandler.php"), `<?php
namespace App\Sales\Features\CompleteTask;
use Symfony\Component\Messenger\Attribute\AsMessageHandler;
#[AsMessageHandler]
final class CompleteTaskHandler {
    public function __invoke(CompleteTaskCommand $c): CompleteTaskResult { return new CompleteTaskResult(); }
}`)
	write(t, filepath.Join(src, "Sales/Features/ListMyTasks/ListMyTasksHandler.php"), `<?php
namespace App\Sales\Features\ListMyTasks;
use Symfony\Component\Messenger\Attribute\AsMessageHandler;
#[AsMessageHandler]
final class ListMyTasksHandler {
    public function __invoke(ListMyTasksQuery $q): array { return []; }
}`)
	// not a handler — must be skipped
	write(t, filepath.Join(src, "Sales/Entity/Task.php"), `<?php
namespace App\Sales\Entity;
class Task { public function __invoke(): void {} }`)

	got, err := Collect(root)
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("messages = %d, want 2 (%+v)", len(got), got)
	}
	// sorted by message: CompleteTaskCommand < ListMyTasksQuery
	c := got[0]
	if c.Kind != "command" || c.Message != "CompleteTaskCommand" || c.Handler != "CompleteTaskHandler" || c.Result != "CompleteTaskResult" {
		t.Errorf("command map = %+v", c)
	}
	q := got[1]
	if q.Kind != "query" || q.Message != "ListMyTasksQuery" || q.Result != "array" {
		t.Errorf("query map = %+v", q)
	}
}
