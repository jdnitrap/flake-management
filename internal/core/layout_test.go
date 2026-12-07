package core

import (
	"strings"
	"testing"
)

func TestManagedPathDendritic(t *testing.T) {
	p, err := managedPath(LayoutDendritic, "ilenovo")
	if err != nil || p != "manager/hosts/ilenovo/managed.json" {
		t.Fatalf("host: %q %v", p, err)
	}
	p, err = managedPath(LayoutDendritic, SharedHost)
	if err != nil || p != "manager/managed.json" {
		t.Fatalf("shared: %q %v", p, err)
	}
	p, err = managedPath(LayoutDendritic, ModulePrefix+"media")
	if err != nil || p != "manager/fleet/media/managed.json" {
		t.Fatalf("fleet: %q %v", p, err)
	}
	p, err = managedPath(LayoutOlympus, "ilenovo")
	if err != nil || p != "hosts/ilenovo/managed.json" {
		t.Fatalf("olympus host: %q %v", p, err)
	}
}

func TestDetectLayout(t *testing.T) {
	r := newRepo(t)
	if got := r.DetectLayout(); got != LayoutOlympus {
		t.Fatalf("empty repo: got %q", got)
	}
	write(t, r, "modules/computers.nix", "{ }\n")
	if got := r.DetectLayout(); got != LayoutDendritic {
		t.Fatalf("computers.nix: got %q", got)
	}
}

func TestCreateMachineDendritic(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	write(t, s.Repo, "modules/computers.nix", "hostExtras = {\n};\n")
	write(t, s.Repo, "flake.nix", "{ outputs = _: { }; }\n")
	res, err := s.CreateMachine(MachineSpec{Name: "labbox", System: "x86_64-linux", Role: "minimal"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"hosts/labbox/hardware-configuration.nix",
		"manager/hosts/labbox/managed.json",
		"modules/features/hosts/host-labbox.nix",
	}
	if strings.Join(res.Files, " ") != strings.Join(want, " ") {
		t.Fatalf("files: %v", res.Files)
	}
	if !res.Registered {
		t.Fatalf("expected Registered after writing hostExtras; snippet=%q", res.Snippet)
	}
	c, _, err := s.Read("modules/computers.nix")
	if err != nil || !strings.Contains(c, "labbox") || !strings.Contains(c, "features.host-labbox") {
		t.Fatalf("computers.nix: %q %v", c, err)
	}
	v, err := s.ManagedView("labbox")
	if err != nil || !v.Exists || v.Path != "manager/hosts/labbox/managed.json" {
		t.Fatalf("view: %+v %v", v, err)
	}
}

func TestAddPackagesDendritic(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	write(t, s.Repo, "manager/hosts/web/managed.json", `{"packages":[],"settings":{}}`)
	v, err := s.AddPackages("web", []string{"git"})
	if err != nil {
		t.Fatal(err)
	}
	if v.Path != "manager/hosts/web/managed.json" || len(v.Packages) != 1 || v.Packages[0] != "git" {
		t.Fatalf("%+v", v)
	}
	c, _, err := s.Read("manager/hosts/web/managed.json")
	if err != nil || !strings.Contains(c, `"git"`) {
		t.Fatalf("content: %q %v", c, err)
	}
}
