package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sofia-ctx/sofia/pkg/php"
)

const userEntity = `<?php
namespace App\User\Entity;

use Doctrine\ORM\Mapping as ORM;
use Symfony\Bridge\Doctrine\Types\UuidType;
use Symfony\Component\Uid\Uuid;

#[ORM\Entity]
#[ORM\Table(name: 'users')]
#[ORM\UniqueConstraint(name: 'uniq_users_email', columns: ['email'])]
class User
{
    #[ORM\Id]
    #[ORM\Column(type: UuidType::NAME, unique: true)]
    private Uuid $id;

    #[ORM\Column(length: 180, unique: true)]
    private string $email;

    #[ORM\Column(type: 'json')]
    private array $roles = [];

    #[ORM\Column(nullable: true)]
    private ?string $note = null;

    #[ORM\Column]
    private bool $approved = false;
}
`

func mustSchema(t *testing.T, src string) *Schema {
	t.Helper()
	sym, err := php.ReadString(src, "Entity.php")
	if err != nil {
		t.Fatalf("ReadString: %v", err)
	}
	sc, err := FromSymbol(sym)
	if err != nil {
		t.Fatalf("FromSymbol: %v", err)
	}
	return sc
}

func TestFromSymbol(t *testing.T) {
	sc := mustSchema(t, userEntity)

	if sc.Table != "users" {
		t.Errorf("Table = %q, want users", sc.Table)
	}
	if sc.Class != "User" {
		t.Errorf("Class = %q, want User", sc.Class)
	}
	if len(sc.Primary) != 1 || sc.Primary[0] != "id" {
		t.Errorf("Primary = %v, want [id]", sc.Primary)
	}

	fields := map[string]Field{}
	for _, f := range sc.Fields {
		fields[f.Name] = f
	}
	if len(fields) != 5 {
		t.Fatalf("fields = %d, want 5", len(fields))
	}

	if id := fields["id"]; id.Type != "uuid" || !id.PK || !id.Unique {
		t.Errorf("id = %+v, want type uuid, pk, unique", id)
	}
	if email := fields["email"]; email.Type != "string" || email.Length != 180 || !email.Unique || email.Nullable {
		t.Errorf("email = %+v, want string(180) unique not-null", email)
	}
	if roles := fields["roles"]; roles.Type != "json" {
		t.Errorf("roles.Type = %q, want json", roles.Type)
	}
	if note := fields["note"]; note.Type != "string" || !note.Nullable {
		t.Errorf("note = %+v, want string nullable (inferred from ?string)", note)
	}
	if approved := fields["approved"]; approved.Type != "boolean" {
		t.Errorf("approved.Type = %q, want boolean (inferred from bool)", approved.Type)
	}

	if len(sc.Uniques) != 1 || sc.Uniques[0].Name != "uniq_users_email" {
		t.Fatalf("Uniques = %v, want one uniq_users_email", sc.Uniques)
	}
	if cols := sc.Uniques[0].Columns; len(cols) != 1 || cols[0] != "email" {
		t.Errorf("unique columns = %v, want [email]", cols)
	}
}

func TestFromSymbolRejectsNonEntity(t *testing.T) {
	src := `<?php
namespace App;
class NotAnEntity {
    private string $x;
}
`
	sym, err := php.ReadString(src, "NotAnEntity.php")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FromSymbol(sym); err == nil {
		t.Error("expected error for class without #[ORM\\Entity]")
	}
}

func TestRelations(t *testing.T) {
	src := `<?php
namespace App\Task\Entity;
use Doctrine\ORM\Mapping as ORM;
use App\User\Entity\User;

#[ORM\Entity]
class Task
{
    #[ORM\Id]
    #[ORM\Column]
    private int $id;

    #[ORM\ManyToOne(targetEntity: User::class)]
    private User $owner;
}
`
	sc := mustSchema(t, src)
	if len(sc.Relations) != 1 {
		t.Fatalf("relations = %d, want 1", len(sc.Relations))
	}
	r := sc.Relations[0]
	if r.Field != "owner" || r.Kind != "ManyToOne" {
		t.Errorf("relation = %+v, want owner ManyToOne", r)
	}
	// id is integer (inferred) and pk
	if len(sc.Fields) != 1 || sc.Fields[0].Type != "integer" || !sc.Fields[0].PK {
		t.Errorf("fields = %+v, want one integer pk", sc.Fields)
	}
}

// fakeProject lays out a minimal src/ tree with two entities plus a non-entity
// PHP file (which must be ignored by the scan) and returns the project root.
func fakeProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("src/User/Entity/User.php", userEntity)
	write("src/Deal/Entity/Deal.php", `<?php
namespace App\Deal\Entity;
use Doctrine\ORM\Mapping as ORM;
#[ORM\Entity]
#[ORM\Table(name: 'deals')]
class Deal {
    #[ORM\Id] #[ORM\Column] private int $id;
}
`)
	// not an entity → must be skipped by isEntitySource prefilter
	write("src/User/Service/Mailer.php", "<?php\nnamespace App\\User\\Service;\nclass Mailer {}\n")
	return root
}

func TestListEntities(t *testing.T) {
	root := fakeProject(t)
	refs, _ := listEntities(root)
	got := map[string]bool{}
	for _, r := range refs {
		got[r.Class] = true
	}
	if len(refs) != 2 || !got["User"] || !got["Deal"] {
		t.Fatalf("listEntities = %+v, want exactly User+Deal", refs)
	}
}

func TestResolveEntityNotFound(t *testing.T) {
	root := fakeProject(t)

	// name miss → typed *notFoundError so Run can render the catalog inline
	_, err := resolveEntity(root, "Zebra")
	var nf *notFoundError
	if !errors.As(err, &nf) || nf.input != "Zebra" {
		t.Fatalf("Zebra: err = %v, want *notFoundError{Zebra}", err)
	}

	// happy path unaffected
	if p, err := resolveEntity(root, "User"); err != nil || !strings.HasSuffix(p, "User.php") {
		t.Fatalf("User: p=%q err=%v", p, err)
	}
	// table-name resolution still works
	if p, err := resolveEntity(root, "deals"); err != nil || !strings.HasSuffix(p, "Deal.php") {
		t.Fatalf("deals(table): p=%q err=%v", p, err)
	}
}

// TestRunNotFoundInlinesCatalog is the P0-3 follow-up: an unknown entity name
// no longer surfaces a bare "try --list" the agent guesses past — it prints the
// full catalog inline (plus a "did you mean" on a near miss) and exits 0, so the
// agent self-corrects in the same turn.
func TestRunNotFoundInlinesCatalog(t *testing.T) {
	root := fakeProject(t)

	// near miss → did-you-mean + full catalog, graceful (nil error / exit 0)
	var buf bytes.Buffer
	if err := Run(Options{Root: root, Input: "Deals", Format: "toon"}, &buf); err != nil {
		t.Fatalf("Run(Deals): %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, `did you mean "Deal"`) {
		t.Errorf("missing suggestion:\n%s", out)
	}
	if !strings.Contains(out, "entities[2]{class,table,fields,path}:") || !strings.Contains(out, "User,users") {
		t.Errorf("catalog not inlined:\n%s", out)
	}

	// far miss → catalog, no suggestion, still graceful
	buf.Reset()
	if err := Run(Options{Root: root, Input: "Zebra", Format: "toon"}, &buf); err != nil {
		t.Fatalf("Run(Zebra): %v", err)
	}
	out = buf.String()
	if strings.Contains(out, "did you mean") {
		t.Errorf("unexpected suggestion for far miss:\n%s", out)
	}
	if !strings.Contains(out, "available entities:") || !strings.Contains(out, "Deal,deals") {
		t.Errorf("catalog not inlined:\n%s", out)
	}

	// existing entity → schema rendered, unaffected
	buf.Reset()
	if err := Run(Options{Root: root, Input: "User", Format: "toon"}, &buf); err != nil {
		t.Fatalf("Run(User): %v", err)
	}
	if out := buf.String(); !strings.Contains(out, "User{table=users") {
		t.Errorf("schema not rendered for existing entity:\n%s", out)
	}
}

func TestRunNotFoundJSON(t *testing.T) {
	root := fakeProject(t)
	var buf bytes.Buffer
	if err := Run(Options{Root: root, Input: "Deals", Format: "json"}, &buf); err != nil {
		t.Fatalf("Run json: %v", err)
	}
	var res notFoundResult
	if err := json.Unmarshal(buf.Bytes(), &res); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	if res.NotFound != "Deals" || res.Suggestion != "Deal" || len(res.Entities) != 2 {
		t.Errorf("res = %+v, want Deals/Deal/2 entities", res)
	}
}

func TestRunNoEntitiesErrors(t *testing.T) {
	// no entities anywhere under root → genuine error (exit 1), not a catalog
	root := t.TempDir()
	if err := Run(Options{Root: root, Input: "User", Format: "toon"}, &bytes.Buffer{}); err == nil {
		t.Error("expected error when no entities exist under root")
	}
}

func TestRunListTOON(t *testing.T) {
	root := fakeProject(t)
	var buf bytes.Buffer
	if err := RunList(Options{Root: root, Format: "toon"}, &buf); err != nil {
		t.Fatalf("RunList: %v", err)
	}
	out := buf.String()
	// header + sorted rows (Deal before User), with resolved table names
	if !strings.HasPrefix(out, "entities[2]{class,table,fields,path}:\n") {
		t.Errorf("header missing:\n%s", out)
	}
	deal := strings.Index(out, "Deal,deals")
	user := strings.Index(out, "User,users")
	if deal < 0 || user < 0 || deal > user {
		t.Errorf("rows missing or unsorted:\n%s", out)
	}
	if strings.Contains(out, "Mailer") {
		t.Errorf("non-entity leaked into list:\n%s", out)
	}
}
