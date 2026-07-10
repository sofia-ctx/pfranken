package routes

import (
	"os"
	"path/filepath"
	"testing"
)

const securityYAML = `security:
    firewalls:
        dev:
            pattern: ^/(_(profiler|wdt)|css)/
            security: false
        login:
            pattern: ^/api/v1/auth/login$
            stateless: true
        api:
            pattern: ^/api
            stateless: true
        main:
            lazy: true
    access_control:
        - { path: ^/api/v1/auth/(login|register), roles: PUBLIC_ACCESS }
        - { path: ^/api, roles: IS_AUTHENTICATED_FULLY }
`

func loadTestSecurity(t *testing.T) *Security {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "config", "packages")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "security.yaml"), []byte(securityYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	sec, err := LoadSecurity(root)
	if err != nil || sec == nil {
		t.Fatalf("LoadSecurity: sec=%v err=%v", sec, err)
	}
	return sec
}

func TestSecurityClassify(t *testing.T) {
	sec := loadTestSecurity(t)

	// firewalls preserved in order (4)
	if len(sec.Firewalls) != 4 || sec.Firewalls[0].Name != "dev" || sec.Firewalls[3].Name != "main" {
		t.Fatalf("firewalls = %+v, want ordered dev..main", sec.Firewalls)
	}
	if !sec.Firewalls[0].Disabled {
		t.Error("dev firewall should be Disabled (security: false)")
	}

	cases := []struct {
		path, fw, access string
	}{
		{"/api/v1/auth/login", "login", "public"},       // login$ matches before ^/api; PUBLIC_ACCESS
		{"/api/v1/auth/register", "api", "public"},      // not login$, so api fw; register is public
		{"/api/v1/me", "api", "IS_AUTHENTICATED_FULLY"}, // api fw; authenticated
		{"/api/v1/users/{id}/approve", "api", "IS_AUTHENTICATED_FULLY"},
		{"/healthz", "main", ""}, // no pattern matches → catch-all main; no access rule
	}
	for _, c := range cases {
		fw, access := sec.Classify(c.path)
		if fw != c.fw || access != c.access {
			t.Errorf("Classify(%q) = (%q,%q), want (%q,%q)", c.path, fw, access, c.fw, c.access)
		}
	}
}

func TestLoadSecurityMissing(t *testing.T) {
	sec, err := LoadSecurity(t.TempDir()) // no security.yaml
	if err != nil || sec != nil {
		t.Errorf("missing security.yaml → want (nil,nil), got (%v,%v)", sec, err)
	}
}
