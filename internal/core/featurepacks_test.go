package core

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFeaturePacksDefaultsAndApply(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	s.Jobs.DataDir = t.TempDir()
	write(t, s.Repo, "modules/computers.nix", sampleComputers)
	write(t, s.Repo, "modules/features/network/openssh.nix", "{ }\n")
	write(t, s.Repo, "modules/features/desktop/desktop-gnome.nix", "{ }\n")

	packs, err := s.ListPacks()
	ok(t, err)
	if len(packs) < 3 {
		t.Fatalf("defaults: %+v", packs)
	}

	ok(t, s.SavePack(FeaturePack{Name: "lab", Features: []string{"openssh", "missing-feat"}, Description: "lab"}))
	res, err := s.ApplyPack("ilenovo", "lab")
	ok(t, err)
	if !contains(res.Enabled, "openssh") || !contains(res.Missing, "missing-feat") {
		t.Fatalf("apply: %+v", res)
	}
	c, _, _ := s.Read("modules/computers.nix")
	if !strings.Contains(c, "features.openssh") {
		t.Fatalf("computers.nix missing openssh: %s", c)
	}
	ok(t, s.DeletePack("lab"))
	packs, _ = s.ListPacks()
	for _, p := range packs {
		if p.Name == "lab" {
			t.Fatal("lab pack still present")
		}
	}
}

func TestFeaturePacksInRepoWithoutDataDir(t *testing.T) {
	s := NewService(newRepo(t))
	s.Layout = LayoutDendritic
	ok(t, s.SavePack(FeaturePack{Name: "x", Features: []string{"openssh"}}))
	abs, inRepo := s.featurePacksPath()
	if !inRepo || abs != "manager/feature-packs.json" {
		t.Fatalf("path %q inRepo=%v", abs, inRepo)
	}
	if _, err := s.Repo.root.Stat("manager/feature-packs.json"); err != nil {
		t.Fatal(err)
	}
	_ = filepath.Separator
}
