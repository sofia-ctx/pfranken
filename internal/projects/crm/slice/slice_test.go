package slice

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

// buildDemoRoot lays out a minimal Sales/CompleteTask feature + its test.
func buildDemoRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	feat := filepath.Join(root, "src", "Context", "Sales", "Features", "CompleteTask")
	write(t, filepath.Join(feat, "Application", "CompleteTaskCommand.php"), `<?php
namespace App\Sales\Features\CompleteTask\Application;
use App\Sales\Entity\CallOutcome;
use Symfony\Component\Uid\Uuid;
final readonly class CompleteTaskCommand {
    public function __construct(public Uuid $taskId, public CallOutcome $outcome, public ?string $note) {}
}`)
	write(t, filepath.Join(feat, "Application", "CompleteTaskHandler.php"), `<?php
namespace App\Sales\Features\CompleteTask\Application;
use Doctrine\ORM\EntityManagerInterface;
use Symfony\Component\Messenger\Attribute\AsMessageHandler;
#[AsMessageHandler]
final readonly class CompleteTaskHandler {
    public function __construct(private EntityManagerInterface $entityManager) {}
    public function __invoke(CompleteTaskCommand $command): CompleteTaskResult { return new CompleteTaskResult(true); }
}`)
	write(t, filepath.Join(feat, "Application", "CompleteTaskResult.php"), `<?php
namespace App\Sales\Features\CompleteTask\Application;
final readonly class CompleteTaskResult {
    public function __construct(public bool $ok, public ?string $message = null) {}
}`)
	write(t, filepath.Join(feat, "EntryPoint", "Http", "CompleteTaskController.php"), `<?php
namespace App\Sales\Features\CompleteTask\EntryPoint\Http;
use App\Sales\Security\TaskVoter;
use Symfony\Component\Routing\Attribute\Route;
use Symfony\Component\Security\Http\Attribute\IsGranted;
final class CompleteTaskController {
    #[Route('/api/v1/tasks/{id}/complete', name: 'api_v1_tasks_complete', methods: ['POST'])]
    #[IsGranted(TaskVoter::WORK, subject: 'task')]
    public function __invoke(): void {}
}`)
	// the matching test folder
	if err := os.MkdirAll(filepath.Join(root, "tests", "Context", "Sales", "Features", "CompleteTask"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestBuildSlice(t *testing.T) {
	root := buildDemoRoot(t)
	s, err := Build(root, "CompleteTask")
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if s.Context != "Sales" || s.Feature != "CompleteTask" {
		t.Errorf("context/feature = %s/%s", s.Context, s.Feature)
	}
	if s.MsgKind != "command" || s.MsgName != "CompleteTaskCommand" || len(s.MsgFields) != 3 {
		t.Errorf("message = %s %s fields=%d", s.MsgKind, s.MsgName, len(s.MsgFields))
	}
	if s.MsgFields[0].Name != "taskId" || s.MsgFields[0].Type != "Uuid" {
		t.Errorf("field[0] = %+v, want taskId Uuid", s.MsgFields[0])
	}
	if s.MsgFields[2].Type != "?string" {
		t.Errorf("nullable field type = %q, want ?string", s.MsgFields[2].Type)
	}
	if s.Handler != "CompleteTaskHandler" || s.HandlerMsg != "CompleteTaskCommand" || s.HandlerResult != "CompleteTaskResult" {
		t.Errorf("handler = %s %s->%s", s.Handler, s.HandlerMsg, s.HandlerResult)
	}
	if len(s.HandlerDeps) != 1 || s.HandlerDeps[0] != "EntityManagerInterface" {
		t.Errorf("handler deps = %v", s.HandlerDeps)
	}
	if s.Result != "CompleteTaskResult" || len(s.ResultFields) != 2 {
		t.Errorf("result = %s fields=%d", s.Result, len(s.ResultFields))
	}
	if s.Controller != "CompleteTaskController" || s.Path != "/api/v1/tasks/{id}/complete" {
		t.Errorf("controller=%s path=%s", s.Controller, s.Path)
	}
	if len(s.Methods) != 1 || s.Methods[0] != "POST" {
		t.Errorf("methods = %v", s.Methods)
	}
	if len(s.Roles) != 1 || s.Roles[0] != "TaskVoter::WORK" {
		t.Errorf("roles = %v, want [TaskVoter::WORK]", s.Roles)
	}
	if !s.HasTest {
		t.Error("HasTest = false, want true")
	}
}

func TestResolveFeatureContextForm(t *testing.T) {
	root := buildDemoRoot(t)
	s, err := Build(root, "Sales/CompleteTask")
	if err != nil || s.Feature != "CompleteTask" {
		t.Fatalf("Context/Feature form: %v (%+v)", err, s)
	}
	if _, err := Build(root, "Nope"); err == nil {
		t.Error("expected error for unknown feature")
	}
}
