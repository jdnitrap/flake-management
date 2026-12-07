package core

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// hasOlympusManagedPaths reports whether olympus-layout managed files still exist.
func (s *Service) hasOlympusManagedPaths() bool {
	if s == nil || s.Repo == nil || s.Repo.root == nil {
		return false
	}
	if _, err := s.Repo.root.Stat("modules/managed.json"); err == nil {
		return true
	}
	if _, err := s.Repo.root.Stat("modules/fleet"); err == nil {
		return true
	}
	entries, err := fs.ReadDir(s.Repo.root.FS(), "hosts")
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := s.Repo.root.Stat(path.Join("hosts", e.Name(), "managed.json")); err == nil {
			return true
		}
	}
	return false
}

// ImportLayout is olympus, mixed, or dendritic for migrate gating.
func (s *Service) ImportLayout() string {
	layout := s.ResolveLayout()
	hasOly := s.hasOlympusManagedPaths()
	hasDen := false
	if s.Repo != nil && s.Repo.root != nil {
		for _, p := range []string{"manager/hosts", "manager/managed.json", "manager/fleet", "manager/apply.nix"} {
			if _, err := s.Repo.root.Stat(p); err == nil {
				hasDen = true
				break
			}
		}
	}
	switch {
	case hasOly && hasDen:
		return "mixed"
	case layout == LayoutOlympus || hasOly:
		return "olympus"
	default:
		return string(layout)
	}
}

// PlanOlympusImport lists the moves from olympus paths into manager/.
func (s *Service) PlanOlympusImport() ([]string, error) {
	kind := s.ImportLayout()
	if kind != "olympus" && kind != "mixed" {
		return nil, errorf(ErrInvalid, "olympus import is only available when the working copy still has olympus managed paths (layout is %s)", kind)
	}
	var steps []string
	entries, err := fs.ReadDir(s.Repo.root.FS(), "hosts")
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() || !machineName.MatchString(e.Name()) {
				continue
			}
			from := path.Join("hosts", e.Name(), "managed.json")
			if _, err := s.Repo.root.Stat(from); err != nil {
				continue
			}
			to := path.Join("manager/hosts", e.Name(), "managed.json")
			steps = append(steps, fmt.Sprintf("move %s → %s", from, to))
		}
	}
	if _, err := s.Repo.root.Stat("modules/managed.json"); err == nil {
		steps = append(steps, "move modules/managed.json → manager/managed.json")
	}
	fleetEntries, err := fs.ReadDir(s.Repo.root.FS(), "modules/fleet")
	if err == nil {
		for _, e := range fleetEntries {
			if !e.IsDir() {
				continue
			}
			from := path.Join("modules/fleet", e.Name())
			to := path.Join("manager/fleet", e.Name())
			steps = append(steps, fmt.Sprintf("move %s → %s", from, to))
		}
	}
	if _, err := s.Repo.root.Stat("manager/apply.nix"); errors.Is(err, fs.ErrNotExist) {
		steps = append(steps, "write stub manager/apply.nix")
	}
	if len(steps) == 0 {
		steps = append(steps, "(nothing to move)")
	}
	return steps, nil
}

// RunOlympusImport performs the planned moves. Require confirm via the HTTP layer.
func (s *Service) RunOlympusImport() ([]string, error) {
	kind := s.ImportLayout()
	if kind != "olympus" && kind != "mixed" {
		return nil, errorf(ErrInvalid, "olympus import is only available when the working copy still has olympus managed paths (layout is %s)", kind)
	}
	var done []string
	moveOne := func(from, to string) error {
		if _, err := s.Repo.root.Stat(from); err != nil {
			return nil // already gone
		}
		if _, err := s.Repo.root.Stat(to); err == nil {
			done = append(done, "skip "+from+" (destination exists)")
			return nil
		}
		if err := s.Move(from, to); err != nil {
			return err
		}
		done = append(done, from+" → "+to)
		return nil
	}

	entries, err := fs.ReadDir(s.Repo.root.FS(), "hosts")
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() || !machineName.MatchString(e.Name()) {
				continue
			}
			from := path.Join("hosts", e.Name(), "managed.json")
			to := path.Join("manager/hosts", e.Name(), "managed.json")
			if err := moveOne(from, to); err != nil {
				return done, err
			}
		}
	}
	if err := moveOne("modules/managed.json", "manager/managed.json"); err != nil {
		return done, err
	}
	fleetEntries, err := fs.ReadDir(s.Repo.root.FS(), "modules/fleet")
	if err == nil {
		for _, e := range fleetEntries {
			if !e.IsDir() {
				continue
			}
			from := path.Join("modules/fleet", e.Name())
			to := path.Join("manager/fleet", e.Name())
			if err := moveOne(from, to); err != nil {
				return done, err
			}
		}
	}
	if _, err := s.Repo.root.Stat("manager/apply.nix"); errors.Is(err, fs.ErrNotExist) {
		stub := `# Created by Flake Management (olympus → dendritic migrate).
# Import this from each host or from the flake the way manager/apply.nix is documented in FORK.md.
{ ... }: { }
`
		if _, err := s.Write("manager/apply.nix", stub, ""); err != nil {
			return done, err
		}
		done = append(done, "wrote manager/apply.nix")
	}
	s.AppendConsoleAudit("migrate-olympus", strings.Join(done, "; "))
	return done, nil
}
