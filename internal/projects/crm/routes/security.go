package routes

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Firewall is one security.yaml firewall (in declaration order — Symfony
// matches the first whose pattern matches the path).
type Firewall struct {
	Name     string
	Pattern  string
	Disabled bool // security: false
	re       *regexp.Regexp
}

// AccessRule is one access_control entry (path regex → required roles).
type AccessRule struct {
	Path  string
	Roles []string
	re    *regexp.Regexp
}

// Security is the parsed firewall/access_control map.
type Security struct {
	Firewalls []Firewall
	Access    []AccessRule
}

// LoadSecurity parses config/packages/security.yaml. Returns (nil, nil) when
// the file is absent — firewall annotations are then simply omitted.
func LoadSecurity(root string) (*Security, error) {
	path := filepath.Join(root, "config", "packages", "security.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var doc struct {
		Security struct {
			Firewalls     yaml.Node `yaml:"firewalls"` // mapping — order matters
			AccessControl []struct {
				Path  string        `yaml:"path"`
				Roles stringOrSlice `yaml:"roles"`
			} `yaml:"access_control"`
		} `yaml:"security"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}

	sec := &Security{}
	fw := doc.Security.Firewalls
	if fw.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(fw.Content); i += 2 {
			f := Firewall{Name: fw.Content[i].Value}
			body := fw.Content[i+1]
			for j := 0; j+1 < len(body.Content); j += 2 {
				switch body.Content[j].Value {
				case "pattern":
					f.Pattern = body.Content[j+1].Value
				case "security":
					f.Disabled = body.Content[j+1].Value == "false"
				}
			}
			if f.Pattern != "" {
				f.re = regexp.MustCompile(f.Pattern)
			}
			sec.Firewalls = append(sec.Firewalls, f)
		}
	}
	for _, ar := range doc.Security.AccessControl {
		rule := AccessRule{Path: ar.Path, Roles: []string(ar.Roles)}
		if ar.Path != "" {
			rule.re = regexp.MustCompile(ar.Path)
		}
		sec.Access = append(sec.Access, rule)
	}
	return sec, nil
}

// Classify returns the firewall guarding a path and the access requirement
// (public / role list / authenticated), per Symfony's first-match rules.
func (sec *Security) Classify(path string) (firewall, access string) {
	for _, f := range sec.Firewalls {
		if f.re == nil || f.re.MatchString(path) { // no pattern = catch-all
			firewall = f.Name
			break
		}
	}
	for _, r := range sec.Access {
		if r.re != nil && r.re.MatchString(path) {
			access = accessLabel(r.Roles)
			break
		}
	}
	return firewall, access
}

func accessLabel(roles []string) string {
	for _, r := range roles {
		if r == "PUBLIC_ACCESS" {
			return "public"
		}
	}
	return strings.Join(roles, "+")
}

// stringOrSlice unmarshals a YAML value that may be a scalar or a sequence
// (access_control `roles` accepts both).
type stringOrSlice []string

func (s *stringOrSlice) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		*s = []string{n.Value}
		return nil
	}
	var xs []string
	if err := n.Decode(&xs); err != nil {
		return err
	}
	*s = xs
	return nil
}
