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

func contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}
