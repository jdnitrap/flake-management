package core

import (
	"strings"
	"testing"
)

const sampleComputers = `# menu
{ config, ... }:
let
  features = config.flake.modules.nixos;
  hostExtras = {
    demo1 = [
      features.desktop-gnome
      features.host-demo1
    ];
    ilenovo = [
      features.openssh
      features.tailscale
      features.host-ilenovo
    ];
    empty = [ ];
  };
in
{
  flake.nixosConfigurations = { };
}
`

func TestParseHostExtras(t *testing.T) {
	got := parseHostExtras(sampleComputers)
	if len(got["demo1"]) != 2 || got["demo1"][0] != "desktop-gnome" || got["demo1"][1] != "host-demo1" {
		t.Fatalf("demo1: %v", got["demo1"])
	}
	if len(got["ilenovo"]) != 3 || got["ilenovo"][1] != "tailscale" {
		t.Fatalf("ilenovo: %v", got["ilenovo"])
	}
	if feats, ok := got["empty"]; !ok || len(feats) != 0 {
		t.Fatalf("empty: %v ok=%v", feats, ok)
	}
}

func TestListFeaturesDendritic(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	write(t, s.Repo, "modules/computers.nix", sampleComputers)
	write(t, s.Repo, "modules/features/desktop/desktop-gnome.nix", "{ }\n")
	write(t, s.Repo, "modules/features/hosts/host-demo1.nix", "{ }\n")
	write(t, s.Repo, "modules/features/network/openssh.nix", "{ }\n")
	write(t, s.Repo, "modules/features/hm-core.nix", "{ }\n") // category ""

	list, err := s.ListFeatures()
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]DendriticFeature{}
	for _, f := range list.Features {
		byName[f.Name] = f
	}
	if f := byName["desktop-gnome"]; f.Category != "desktop" || f.Path != "modules/features/desktop/desktop-gnome.nix" ||
		len(f.Hosts) != 1 || f.Hosts[0] != "demo1" {
		t.Fatalf("desktop-gnome: %+v", f)
	}
	if f := byName["hm-core"]; f.Category != "" || len(f.Hosts) != 0 {
		t.Fatalf("hm-core: %+v", f)
	}
	if f := byName["openssh"]; len(f.Hosts) != 1 || f.Hosts[0] != "ilenovo" {
		t.Fatalf("openssh hosts: %+v", f)
	}
	if len(list.HostFeatures["demo1"]) != 2 {
		t.Fatalf("hostFeatures demo1: %v", list.HostFeatures["demo1"])
	}
}

func TestListFeaturesEmptyOnOlympus(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutOlympus
	list, err := s.ListFeatures()
	ok(t, err)
	if len(list.Features) != 0 || len(list.HostFeatures) != 0 {
		t.Fatalf("olympus should list no features: %+v", list)
	}
}

func TestSetHostFeature(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	write(t, s.Repo, "modules/computers.nix", sampleComputers)

	ok(t, s.SetHostFeature("demo1", "openssh", true))
	c, _, err := s.Read("modules/computers.nix")
	if err != nil || !strings.Contains(c, "features.openssh") {
		t.Fatalf("after add: %q %v", c, err)
	}
	got := parseHostExtras(c)
	if !contains(got["demo1"], "openssh") || !contains(got["demo1"], "desktop-gnome") {
		t.Fatalf("demo1 after add: %v", got["demo1"])
	}

	ok(t, s.SetHostFeature("demo1", "desktop-gnome", false))
	c, _, _ = s.Read("modules/computers.nix")
	got = parseHostExtras(c)
	if contains(got["demo1"], "desktop-gnome") || !contains(got["demo1"], "openssh") {
		t.Fatalf("demo1 after remove: %v", got["demo1"])
	}

	ok(t, s.SetHostFeature("empty", "openssh", true))
	c, _, _ = s.Read("modules/computers.nix")
	got = parseHostExtras(c)
	if !contains(got["empty"], "openssh") {
		t.Fatalf("empty after expand: %v\n%s", got["empty"], c)
	}

	isErr(t, s.SetHostFeature("missing", "openssh", true), ErrNotFound)
	isErr(t, s.SetHostFeature("demo1", "../x", true), ErrInvalid)
	isErr(t, s.SetHostFeature("BadHost", "openssh", true), ErrInvalid)
}

func TestSetHostFeatureNeedsDendritic(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutOlympus
	write(t, s.Repo, "modules/computers.nix", sampleComputers)
	isErr(t, s.SetHostFeature("demo1", "openssh", true), ErrInvalid)
}

func TestCreateDeleteFeature(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	write(t, s.Repo, "modules/computers.nix", sampleComputers)
	write(t, s.Repo, "modules/features/network/openssh.nix", "{ }\n")

	f, err := s.CreateFeature("my-vpn", "")
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "my-vpn" || f.Category != "custom" || f.Path != "modules/features/custom/my-vpn.nix" {
		t.Fatalf("%+v", f)
	}
	c, _, err := s.Read(f.Path)
	if err != nil || !strings.Contains(c, `flake.modules.nixos."my-vpn"`) {
		t.Fatalf("stub: %q %v", c, err)
	}
	ok(t, s.SetHostFeature("demo1", "my-vpn", true))

	_, err = s.CreateFeature("my-vpn", "other")
	isErr(t, err, ErrConflict)
	isErr(t, func() error { _, e := s.CreateFeature("../x", ""); return e }(), ErrInvalid)

	ok(t, s.DeleteFeature("my-vpn"))
	_, _, err = s.Read("modules/features/custom/my-vpn.nix")
	isErr(t, err, ErrNotFound)
	c, _, err = s.Read("modules/computers.nix")
	if err != nil {
		t.Fatal(err)
	}
	got := parseHostExtras(c)
	if contains(got["demo1"], "my-vpn") {
		t.Fatalf("still assigned after delete: %v", got["demo1"])
	}
	isErr(t, s.DeleteFeature("my-vpn"), ErrNotFound)

	s.Layout = LayoutOlympus
	isErr(t, func() error { _, e := s.CreateFeature("x", ""); return e }(), ErrInvalid)
}

func contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

const sampleComputersWithComments = `# menu
{ config, ... }:
let
  features = config.flake.modules.nixos;
  hostExtras = {
    # keep me
    demo1 = [
      features.desktop-gnome
      # keep me inside demo1
      features.host-demo1
    ];

    demo2 = [
      features.openssh
      features.host-demo2
    ];
  };
in
{
  flake.nixosConfigurations = { };
}
`

func TestComputersPreserveComments(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	write(t, s.Repo, "modules/computers.nix", sampleComputersWithComments)

	ok(t, s.SetHostFeature("demo1", "openssh", true))
	c, _, err := s.Read("modules/computers.nix")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c, "# keep me") || !strings.Contains(c, "# keep me inside demo1") {
		t.Fatalf("lost comments after add:\n%s", c)
	}
	if !strings.Contains(c, "\n\n    demo2") {
		t.Fatalf("lost blank line before demo2:\n%s", c)
	}
	demo2Before := extractHostBlock(c, "demo2")

	ok(t, s.SetHostFeature("demo1", "desktop-gnome", false))
	c, _, _ = s.Read("modules/computers.nix")
	if !strings.Contains(c, "# keep me") || !strings.Contains(c, "# keep me inside demo1") {
		t.Fatalf("lost comments after remove:\n%s", c)
	}
	if extractHostBlock(c, "demo2") != demo2Before {
		t.Fatalf("demo2 changed:\nbefore=%q\nafter=%q", demo2Before, extractHostBlock(c, "demo2"))
	}
}

func TestComputersIdempotent(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	write(t, s.Repo, "modules/computers.nix", sampleComputers)
	before, hash, err := s.Read("modules/computers.nix")
	if err != nil {
		t.Fatal(err)
	}
	ok(t, s.SetHostFeature("ilenovo", "openssh", true)) // already enabled
	after, hash2, _ := s.Read("modules/computers.nix")
	if after != before || hash2 != hash {
		t.Fatalf("enable already-on changed file:\n%s", after)
	}
	ok(t, s.SetHostFeature("demo1", "missing-feat", false)) // not present
	after, hash2, _ = s.Read("modules/computers.nix")
	if after != before || hash2 != hash {
		t.Fatalf("disable missing changed file:\n%s", after)
	}
}

func TestComputersRoundTrip(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	write(t, s.Repo, "modules/computers.nix", sampleComputersWithComments)
	before, _, _ := s.Read("modules/computers.nix")
	demo2Before := extractHostBlock(before, "demo2")

	ok(t, s.SetHostFeature("demo1", "openssh", true))
	ok(t, s.SetHostFeature("demo1", "desktop-gnome", false))
	ok(t, s.SetHostFeature("demo1", "desktop-gnome", true))

	c, _, err := s.Read("modules/computers.nix")
	if err != nil {
		t.Fatal(err)
	}
	got := parseHostExtras(c)
	if !contains(got["demo1"], "openssh") || !contains(got["demo1"], "desktop-gnome") || !contains(got["demo1"], "host-demo1") {
		t.Fatalf("demo1 after round-trip: %v", got["demo1"])
	}
	if extractHostBlock(c, "demo2") != demo2Before {
		t.Fatalf("demo2 mutated:\nbefore=%q\nafter=%q", demo2Before, extractHostBlock(c, "demo2"))
	}
}

func TestComputersFeatureNameTable(t *testing.T) {
	base := `{ config, ... }:
let
  features = config.flake.modules.nixos;
  hostExtras = {
    box = [
      features.host-box
    ];
  };
in
{ }
`
	names := []string{"openssh", "desktop-gnome", "hm_core", "a-b_c", "Tail_scale-1"}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			s := NewService(newRepo(t))
			s.Layout = LayoutDendritic
			write(t, s.Repo, "modules/computers.nix", base)
			ok(t, s.SetHostFeature("box", name, true))
			c, _, _ := s.Read("modules/computers.nix")
			if strings.Count(c, "{") != strings.Count(c, "}") || strings.Count(c, "[") != strings.Count(c, "]") {
				t.Fatalf("brace mismatch after enable %s:\n%s", name, c)
			}
			if !contains(parseHostExtras(c)["box"], name) {
				t.Fatalf("missing %s: %v\n%s", name, parseHostExtras(c)["box"], c)
			}
			ok(t, s.SetHostFeature("box", name, false))
			c, _, _ = s.Read("modules/computers.nix")
			if strings.Count(c, "{") != strings.Count(c, "}") || strings.Count(c, "[") != strings.Count(c, "]") {
				t.Fatalf("brace mismatch after disable %s:\n%s", name, c)
			}
			if contains(parseHostExtras(c)["box"], name) {
				t.Fatalf("still has %s: %v", name, parseHostExtras(c)["box"])
			}
			if !contains(parseHostExtras(c)["box"], "host-box") {
				t.Fatalf("lost host-box: %v", parseHostExtras(c)["box"])
			}
		})
	}
}

func TestEnsureHostInComputers(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	write(t, s.Repo, "modules/computers.nix", "hostExtras = {\n};\n")
	ok(t, s.EnsureHostInComputers("labbox", []string{"openssh", "host-labbox"}))
	c, _, err := s.Read("modules/computers.nix")
	if err != nil {
		t.Fatal(err)
	}
	got := parseHostExtras(c)
	if !contains(got["labbox"], "openssh") || !contains(got["labbox"], "host-labbox") {
		t.Fatalf("%v\n%s", got["labbox"], c)
	}
	before := c
	ok(t, s.EnsureHostInComputers("labbox", []string{"openssh", "host-labbox"}))
	after, _, _ := s.Read("modules/computers.nix")
	if after != before {
		t.Fatalf("idempotent EnsureHost changed file:\n%s", after)
	}
}

// extractHostBlock returns the host = [ … ]; span for byte-stable comparisons.
func extractHostBlock(content, host string) string {
	lines := strings.Split(content, "\n")
	start, end := -1, -1
	depth := 0
	prefix := host + " ="
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if start < 0 {
			if strings.HasPrefix(trim, prefix) || strings.HasPrefix(trim, host+"=") {
				start = i
				for _, r := range line {
					switch r {
					case '[':
						depth++
					case ']':
						depth--
					}
				}
				if depth <= 0 {
					end = i
					break
				}
			}
			continue
		}
		for _, r := range line {
			switch r {
			case '[':
				depth++
			case ']':
				depth--
			}
		}
		if depth <= 0 {
			end = i
			break
		}
	}
	if start < 0 || end < 0 {
		return ""
	}
	return strings.Join(lines[start:end+1], "\n")
}
