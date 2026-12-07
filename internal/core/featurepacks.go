package core

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
)

// FeaturePack is a named set of dendritic features to enable on a host.
type FeaturePack struct {
	Name        string   `json:"name"`
	Features    []string `json:"features"`
	Description string   `json:"description,omitempty"`
}

// ApplyPackResult is what ApplyPack returns.
type ApplyPackResult struct {
	Host     string   `json:"host"`
	Pack     string   `json:"pack"`
	Enabled  []string `json:"enabled"`
	Missing  []string `json:"missing"`
	Warnings []string `json:"warnings,omitempty"`
}

func defaultFeaturePacks() []FeaturePack {
	return []FeaturePack{
		{Name: "desktop", Features: []string{"desktop-gnome"}, Description: "Desktop workstation"},
		{Name: "server", Features: []string{"openssh"}, Description: "Headless server"},
		{Name: "minimal", Features: []string{"openssh"}, Description: "Minimal SSH-only host"},
	}
}

func (s *Service) featurePacksPath() (abs string, inRepo bool) {
	return s.preferDataElseRepo("feature-packs.json", "manager/feature-packs.json")
}

func (s *Service) readFeaturePacks() ([]FeaturePack, error) {
	abs, inRepo := s.featurePacksPath()
	var raw []byte
	var err error
	if inRepo {
		content, _, err := s.Read(abs)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return defaultFeaturePacks(), nil
			}
			return nil, err
		}
		raw = []byte(content)
	} else {
		raw, err = os.ReadFile(abs)
		if err != nil {
			if os.IsNotExist(err) {
				return defaultFeaturePacks(), nil
			}
			return nil, err
		}
	}
	var packs []FeaturePack
	if err := json.Unmarshal(raw, &packs); err != nil {
		return nil, errorf(ErrInvalid, "feature-packs.json: %v", err)
	}
	if packs == nil {
		packs = []FeaturePack{}
	}
	return packs, nil
}

func (s *Service) writeFeaturePacks(packs []FeaturePack) error {
	if packs == nil {
		packs = []FeaturePack{}
	}
	b, err := json.MarshalIndent(packs, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	abs, inRepo := s.featurePacksPath()
	if inRepo {
		_, hash, _ := s.Read(abs)
		_, err := s.Write(abs, string(b), hash)
		return err
	}
	if err := ensureParent(abs); err != nil {
		return err
	}
	return writeAtomic(abs, b)
}

// ListPacks returns saved feature packs, or the built-in defaults when none are stored.
func (s *Service) ListPacks() ([]FeaturePack, error) {
	return s.readFeaturePacks()
}

// SavePack creates or replaces a pack by name.
func (s *Service) SavePack(p FeaturePack) error {
	p.Name = strings.TrimSpace(p.Name)
	if !moduleName.MatchString(p.Name) {
		return errorf(ErrInvalid, "invalid pack name %q", p.Name)
	}
	feats := make([]string, 0, len(p.Features))
	seen := map[string]bool{}
	for _, f := range p.Features {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if !moduleName.MatchString(f) {
			return errorf(ErrInvalid, "invalid feature name %q in pack %s", f, p.Name)
		}
		if seen[f] {
			continue
		}
		seen[f] = true
		feats = append(feats, f)
	}
	p.Features = feats
	packs, err := s.readFeaturePacks()
	if err != nil {
		return err
	}
	found := false
	for i := range packs {
		if packs[i].Name == p.Name {
			packs[i] = p
			found = true
			break
		}
	}
	if !found {
		packs = append(packs, p)
	}
	slices.SortFunc(packs, func(a, b FeaturePack) int { return strings.Compare(a.Name, b.Name) })
	return s.writeFeaturePacks(packs)
}

// DeletePack removes a pack by name.
func (s *Service) DeletePack(name string) error {
	name = strings.TrimSpace(name)
	packs, err := s.readFeaturePacks()
	if err != nil {
		return err
	}
	n := slices.DeleteFunc(packs, func(p FeaturePack) bool { return p.Name == name })
	if len(n) == len(packs) {
		return errorf(ErrNotFound, "there is no feature pack %s", name)
	}
	return s.writeFeaturePacks(n)
}

// ApplyPack enables each feature in the pack on host; missing features are skipped with warnings.
func (s *Service) ApplyPack(host, packName string) (ApplyPackResult, error) {
	out := ApplyPackResult{Host: host, Pack: packName, Enabled: []string{}, Missing: []string{}, Warnings: []string{}}
	if !machineName.MatchString(host) {
		return out, errorf(ErrInvalid, "invalid machine name %q", host)
	}
	packs, err := s.readFeaturePacks()
	if err != nil {
		return out, err
	}
	var pack *FeaturePack
	for i := range packs {
		if packs[i].Name == packName {
			pack = &packs[i]
			break
		}
	}
	if pack == nil {
		return out, errorf(ErrNotFound, "there is no feature pack %s", packName)
	}
	list, err := s.ListFeatures()
	if err != nil {
		return out, err
	}
	known := map[string]bool{}
	for _, f := range list.Features {
		known[f.Name] = true
	}
	for _, feat := range pack.Features {
		if !known[feat] {
			out.Missing = append(out.Missing, feat)
			out.Warnings = append(out.Warnings, "feature "+feat+" is not in modules/features; skipped")
			continue
		}
		if err := s.SetHostFeature(host, feat, true); err != nil {
			return out, err
		}
		out.Enabled = append(out.Enabled, feat)
	}
	s.AppendConsoleAudit("pack-apply", host+" "+packName+" "+strings.Join(out.Enabled, ","))
	return out, nil
}

// PacksCount is the number of packs for Info().
func (s *Service) PacksCount() int {
	packs, err := s.readFeaturePacks()
	if err != nil {
		return 0
	}
	return len(packs)
}
