package routes

import (
	"testing"

	"github.com/sofia-ctx/sofia/pkg/php"
)

func routesOf(t *testing.T, src string) []Route {
	t.Helper()
	sym, err := php.ReadString(src, "C.php")
	if err != nil {
		t.Fatalf("ReadString: %v", err)
	}
	return fromSymbol(sym)
}

func TestFromSymbolRouteWithRole(t *testing.T) {
	src := `<?php
namespace App\User\Features\ApproveUser\EntryPoint\Http;
use Symfony\Component\Routing\Attribute\Route;
use Symfony\Component\Security\Http\Attribute\IsGranted;

#[IsGranted('ROLE_OWNER')]
final class ApproveUserController
{
    #[Route('/api/v1/users/{id}/approve', name: 'api_v1_users_approve', methods: ['POST'])]
    public function __invoke(string $id): void {}
}
`
	rs := routesOf(t, src)
	if len(rs) != 1 {
		t.Fatalf("routes = %d, want 1", len(rs))
	}
	r := rs[0]
	if r.Path != "/api/v1/users/{id}/approve" {
		t.Errorf("path = %q", r.Path)
	}
	if r.Name != "api_v1_users_approve" {
		t.Errorf("name = %q", r.Name)
	}
	if len(r.Methods) != 1 || r.Methods[0] != "POST" {
		t.Errorf("methods = %v, want [POST]", r.Methods)
	}
	if len(r.Roles) != 1 || r.Roles[0] != "ROLE_OWNER" {
		t.Errorf("roles = %v, want [ROLE_OWNER] (class IsGranted)", r.Roles)
	}
	if r.Controller != "ApproveUserController" {
		t.Errorf("controller = %q", r.Controller)
	}
	if r.Action != "" {
		t.Errorf("action = %q, want empty for __invoke", r.Action)
	}
}

func TestFromSymbolPublicRouteNoRole(t *testing.T) {
	src := `<?php
namespace App\User\Features\Me\EntryPoint\Http;
use Symfony\Component\Routing\Attribute\Route;

final class MeController
{
    #[Route('/api/v1/me', name: 'api_v1_me', methods: ['GET'])]
    public function __invoke(): void {}
}
`
	rs := routesOf(t, src)
	if len(rs) != 1 || len(rs[0].Roles) != 0 {
		t.Fatalf("want 1 route with no roles, got %+v", rs)
	}
}

func TestClassPrefixAndMethodName(t *testing.T) {
	src := `<?php
namespace App\Api;
use Symfony\Component\Routing\Attribute\Route;

#[Route('/api/v1')]
final class WidgetController
{
    #[Route('/widgets', name: 'widgets_list', methods: ['GET', 'HEAD'])]
    public function list(): void {}
}
`
	rs := routesOf(t, src)
	if len(rs) != 1 {
		t.Fatalf("routes = %d, want 1", len(rs))
	}
	if rs[0].Path != "/api/v1/widgets" {
		t.Errorf("path = %q, want prefix+path /api/v1/widgets", rs[0].Path)
	}
	if rs[0].Action != "list" {
		t.Errorf("action = %q, want list (named, non-__invoke)", rs[0].Action)
	}
	if len(rs[0].Methods) != 2 {
		t.Errorf("methods = %v, want [GET HEAD]", rs[0].Methods)
	}
}
