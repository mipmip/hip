package config

import (
	"strings"
	"testing"
)

func TestTangledDefaults(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg, err := Parse([]byte(`
providers:
  - name: tg
    type: tangled
    short: tg
    username: alice.example.com
  - name: gh
    type: github
    short: gh
    username: me
`))
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Providers[0].Knot; got != DefaultTangledKnot {
		t.Errorf("tangled Knot = %q, want %q", got, DefaultTangledKnot)
	}
	if got := cfg.Providers[1].Knot; got != "" {
		t.Errorf("github Knot = %q, want empty", got)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestTangledCustomKnotAndPorts(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg, err := Parse([]byte(`
providers:
  - name: tg
    type: tangled
    short: tg
    username: alice.example.com
    knot: knot-a.example.org
    knot_ssh_ports:
      knot-a.example.org: 22
      knot-b.example.org: 2200
`))
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	p := &cfg.Providers[0]
	if p.Knot != "knot-a.example.org" {
		t.Errorf("Knot = %q", p.Knot)
	}
	cases := map[string]int{
		"knot-a.example.org": 22,
		"knot-b.example.org": 2200,
		"knot-c.example.org": DefaultTangledSSHPort,
	}
	for knot, want := range cases {
		if got := p.TangledSSHPort(knot); got != want {
			t.Errorf("TangledSSHPort(%q) = %d, want %d", knot, got, want)
		}
	}
}

func TestTangledValidation(t *testing.T) {
	tests := []struct {
		name    string
		p       Provider
		wantErr string
	}{
		{
			name: "tangled type valid",
			p:    Provider{Name: "tg", Type: ProviderTangled, Short: "tg", Username: "a.example.com"},
		},
		{
			name:    "knot on github",
			p:       Provider{Name: "gh", Type: ProviderGitHub, Short: "gh", Username: "me", Knot: "k.example.org"},
			wantErr: `provider "gh": field "knot"`,
		},
		{
			name:    "ports on gitlab",
			p:       Provider{Name: "gl", Type: ProviderGitLab, Short: "gl", Username: "me", KnotSSHPorts: map[string]int{"k": 22}},
			wantErr: `provider "gl": field "knot_ssh_ports"`,
		},
		{
			name:    "port too high",
			p:       Provider{Name: "tg", Type: ProviderTangled, Short: "tg", Username: "a", KnotSSHPorts: map[string]int{"k.example.org": 70000}},
			wantErr: `knot "k.example.org" has invalid port 70000`,
		},
		{
			name:    "port zero",
			p:       Provider{Name: "tg", Type: ProviderTangled, Short: "tg", Username: "a", KnotSSHPorts: map[string]int{"k.example.org": 0}},
			wantErr: "invalid port 0",
		},
		{
			name:    "empty host",
			p:       Provider{Name: "tg", Type: ProviderTangled, Short: "tg", Username: "a", KnotSSHPorts: map[string]int{" ": 22}},
			wantErr: "empty knot host",
		},
		{
			name:    "unknown type names tangled",
			p:       Provider{Name: "bb", Type: "bitbucket", Short: "bb", Username: "a"},
			wantErr: "want github, codeberg, gitlab or tangled",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := (&Config{Providers: []Provider{tt.p}}).Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}
