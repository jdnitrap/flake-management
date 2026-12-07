package core

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

const computersPath = "modules/computers.nix"

// DendriticFeature is one modules/features/**/*.nix entry and the hosts that list it.
type DendriticFeature struct {
	Name     string   `json:"name"`
	Path     string   `json:"path"`
	Category string   `json:"category"` // parent dir under features/, or "" if the file sits directly there
	Hosts    []string `json:"hosts"`
}

// FeaturesList is GET /api/features.
type FeaturesList struct {
	Features     []DendriticFeature  `json:"features"`
	HostFeatures map[string][]string `json:"hostFeatures"` // host → feature names in computers.nix
}

var (
	hostExtrasOpen = regexp.MustCompile(`(?m)^\s*hostExtras\s*=\s*\{`)
	hostKeyLine    = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_-]*)\s*=\s*\[`)
	featureRefLine = regexp.MustCompile(`^\s*features\.([A-Za-z_][A-Za-z0-9_-]*)\s*;?\s*(?:#.*)?$`)
)

// ListFeatures walks modules/features and parses hostExtras in computers.nix.
// Only meaningful for a dendritic layout.
func (s *Service) ListFeatures() (FeaturesList, error) {
	out := FeaturesList{Features: []DendriticFeature{}, HostFeatures: map[string][]string{}}
	if s.ResolveLayout() != LayoutDendritic {
		// Olympus fleets have no computers.nix feature menu; empty list for the UI.
		return out, nil
	}
	hostFeats, err := s.parseHostExtras()
	if err != nil {
		return out, err
	}
	out.HostFeatures = hostFeats

	byName := map[string]*DendriticFeature{}
	err = fs.WalkDir(s.Repo.root.FS(), "modules/features", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == "modules/features" {
				return nil // missing features dir: empty list
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".nix") {
			return nil
		}
		rel := strings.TrimPrefix(p, "modules/features/")
		name := strings.TrimSuffix(path.Base(rel), ".nix")
		if !moduleName.MatchString(name) {
			return nil
		}
		cat := ""
		if dir := path.Dir(rel); dir != "." {
			cat = strings.SplitN(dir, "/", 2)[0]
		}
		f := &DendriticFeature{Name: name, Path: p, Category: cat, Hosts: []string{}}
		byName[name] = f
		return nil
	})
	if err != nil {
		return out, err
	}
	for host, feats := range hostFeats {
		for _, n := range feats {
			if f, ok := byName[n]; ok {
				f.Hosts = append(f.Hosts, host)
			}
		}
	}
	for _, f := range byName {
		slices.Sort(f.Hosts)
		out.Features = append(out.Features, *f)
	}
	slices.SortFunc(out.Features, func(a, b DendriticFeature) int {
		if a.Category != b.Category {
			return strings.Compare(a.Category, b.Category)
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out, nil
}

// SetHostFeature adds or removes features.<feature> in host's hostExtras list.
func (s *Service) SetHostFeature(host, feature string, enable bool) error {
	if s.ResolveLayout() != LayoutDendritic {
		return errorf(ErrInvalid, "features are only available in a dendritic fleet (modules/computers.nix)")
	}
	if !machineName.MatchString(host) {
		return errorf(ErrInvalid, "invalid machine name %q", host)
	}
	if !moduleName.MatchString(feature) {
		return errorf(ErrInvalid, "invalid feature name %q: letters, digits, _ and -, starting with a letter or _", feature)
	}
	content, hash, err := s.Read(computersPath)
	if err != nil {
		return err
	}
	next, err := editHostFeature(content, host, feature, enable)
	if err != nil {
		return err
	}
	if next == content {
		return nil
	}
	_, err = s.Write(computersPath, next, hash)
	if err == nil {
		action := "feature-disable"
		if enable {
			action = "feature-enable"
		}
		s.AppendConsoleAudit(action, host+" "+feature)
	}
	return err
}

// FeaturePreview is POST /api/features/preview.
type FeaturePreview struct {
	Before string `json:"before"`
	After  string `json:"after"`
	Diff   string `json:"diff"`
}

// PreviewHostFeature computes the computers.nix change without writing.
func (s *Service) PreviewHostFeature(host, feature string, enable bool) (FeaturePreview, error) {
	out := FeaturePreview{}
	if s.ResolveLayout() != LayoutDendritic {
		return out, errorf(ErrInvalid, "features are only available in a dendritic fleet (modules/computers.nix)")
	}
	if !machineName.MatchString(host) {
		return out, errorf(ErrInvalid, "invalid machine name %q", host)
	}
	if !moduleName.MatchString(feature) {
		return out, errorf(ErrInvalid, "invalid feature name %q: letters, digits, _ and -, starting with a letter or _", feature)
	}
	content, _, err := s.Read(computersPath)
	if err != nil {
		return out, err
	}
	next, err := editHostFeature(content, host, feature, enable)
	if err != nil {
		return out, err
	}
	out.Before, out.After = content, next
	out.Diff = unifiedDiff(computersPath, content, next)
	return out, nil
}

// CreateFeature writes modules/features/<category>/<name>.nix (dendritic only).
// Category defaults to "custom". Does not assign the feature to any host.
func (s *Service) CreateFeature(name, category string) (DendriticFeature, error) {
	if s.ResolveLayout() != LayoutDendritic {
		return DendriticFeature{}, errorf(ErrInvalid, "features are only available in a dendritic fleet (modules/computers.nix)")
	}
	name = strings.TrimSpace(name)
	category = strings.TrimSpace(category)
	if category == "" {
		category = "custom"
	}
	if !moduleName.MatchString(name) {
		return DendriticFeature{}, errorf(ErrInvalid, "invalid feature name %q: letters, digits, _ and -, starting with a letter or _", name)
	}
	if !moduleName.MatchString(category) {
		return DendriticFeature{}, errorf(ErrInvalid, "invalid feature category %q: letters, digits, _ and -, starting with a letter or _", category)
	}
	list, err := s.ListFeatures()
	if err != nil {
		return DendriticFeature{}, err
	}
	for _, f := range list.Features {
		if f.Name == name {
			return DendriticFeature{}, errorf(ErrConflict, "there is already a feature %s at %s", name, f.Path)
		}
	}
	p := path.Join("modules/features", category, name+".nix")
	stub := fmt.Sprintf(`# Created by Flake Management (dendritic feature stub). Hand-edit freely.
{
  flake.modules.nixos.%q = { pkgs, lib, config, ... }: {
    # Add options for this feature.
  };
}
`, name)
	if _, err := s.Write(p, stub, ""); err != nil {
		return DendriticFeature{}, err
	}
	return DendriticFeature{Name: name, Path: p, Category: category, Hosts: []string{}}, nil
}

// DeleteFeature removes the feature file if found and strips it from every host in computers.nix.
func (s *Service) DeleteFeature(name string) error {
	if s.ResolveLayout() != LayoutDendritic {
		return errorf(ErrInvalid, "features are only available in a dendritic fleet (modules/computers.nix)")
	}
	name = strings.TrimSpace(name)
	if !moduleName.MatchString(name) {
		return errorf(ErrInvalid, "invalid feature name %q: letters, digits, _ and -, starting with a letter or _", name)
	}
	list, err := s.ListFeatures()
	if err != nil {
		return err
	}
	var found *DendriticFeature
	for i := range list.Features {
		if list.Features[i].Name == name {
			found = &list.Features[i]
			break
		}
	}
	if found == nil {
		return errorf(ErrNotFound, "there is no feature %s", name)
	}
	for host, feats := range list.HostFeatures {
		if slices.Contains(feats, name) {
			if err := s.SetHostFeature(host, name, false); err != nil {
				return err
			}
		}
	}
	return s.Delete(found.Path)
}

// EnsureHostInComputers inserts host into hostExtras with the given feature refs
// (e.g. openssh, host-<name>) when the host is not already listed.
func (s *Service) EnsureHostInComputers(host string, features []string) error {
	if !machineName.MatchString(host) {
		return errorf(ErrInvalid, "invalid machine name %q", host)
	}
	for _, f := range features {
		if !moduleName.MatchString(f) {
			return errorf(ErrInvalid, "invalid feature name %q: letters, digits, _ and -, starting with a letter or _", f)
		}
	}
	content, hash, err := s.Read(computersPath)
	if err != nil {
		return err
	}
	next, err := insertHostExtras(content, host, features)
	if err != nil {
		return err
	}
	if next == content {
		return nil
	}
	_, err = s.Write(computersPath, next, hash)
	return err
}

// insertHostExtras adds a host = [ features… ]; block before the closing } of hostExtras.
func insertHostExtras(content, host string, features []string) (string, error) {
	loc := hostExtrasOpen.FindStringIndex(content)
	if loc == nil {
		return "", errorf(ErrInvalid, "%s has no hostExtras = { … } block", computersPath)
	}
	if _, ok := parseHostExtras(content)[host]; ok {
		return content, nil
	}
	depth := 1
	closeAt := -1
	for i := loc[1]; i < len(content); i++ {
		switch content[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				closeAt = i
			}
		}
		if closeAt >= 0 {
			break
		}
	}
	if closeAt < 0 {
		return "", errorf(ErrInvalid, "%s hostExtras is not closed", computersPath)
	}
	openLineStart := strings.LastIndex(content[:loc[0]], "\n") + 1
	openIndent := content[openLineStart:loc[0]]
	hostIndent := openIndent + "  "
	listIndent := hostIndent + "  "
	var block strings.Builder
	block.WriteString(hostIndent)
	block.WriteString(host)
	block.WriteString(" = [\n")
	for _, f := range features {
		block.WriteString(listIndent)
		block.WriteString("features.")
		block.WriteString(f)
		block.WriteByte('\n')
	}
	block.WriteString(hostIndent)
	block.WriteString("];\n")
	return content[:closeAt] + block.String() + content[closeAt:], nil
}

// parseHostExtras reads modules/computers.nix and returns host → feature names.
func (s *Service) parseHostExtras() (map[string][]string, error) {
	content, _, err := s.Read(computersPath)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return map[string][]string{}, nil
		}
		return nil, err
	}
	return parseHostExtras(content), nil
}

func parseHostExtras(content string) map[string][]string {
	out := map[string][]string{}
	loc := hostExtrasOpen.FindStringIndex(content)
	if loc == nil {
		return out
	}
	body := content[loc[1]:]
	depth := 1 // already inside the opening {
	lines := strings.Split(body, "\n")
	var host string
	var listDepth int
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if host == "" {
			for _, r := range trimmed {
				switch r {
				case '{':
					depth++
				case '}':
					depth--
					if depth == 0 {
						return out
					}
				}
			}
			if m := hostKeyLine.FindStringSubmatch(line); m != nil {
				host = m[1]
				listDepth = 1
				// same line may close: host = [ ]; 
				rest := line[len(m[0]):]
				for _, r := range rest {
					switch r {
					case '[':
						listDepth++
					case ']':
						listDepth--
					}
				}
				if listDepth <= 0 {
					out[host] = out[host] // ensure key
					if out[host] == nil {
						out[host] = []string{}
					}
					host = ""
				}
			}
			continue
		}
		if m := featureRefLine.FindStringSubmatch(line); m != nil {
			out[host] = append(out[host], m[1])
		}
		for _, r := range line {
			switch r {
			case '[':
				listDepth++
			case ']':
				listDepth--
			}
		}
		if listDepth <= 0 {
			if out[host] == nil {
				out[host] = []string{}
			}
			host = ""
		}
	}
	return out
}

// editHostFeature inserts or removes features.<feature> in host's [ ] list.
func editHostFeature(content, host, feature string, enable bool) (string, error) {
	loc := hostExtrasOpen.FindStringIndex(content)
	if loc == nil {
		return "", errorf(ErrInvalid, "%s has no hostExtras = { … } block", computersPath)
	}
	lines := strings.Split(content, "\n")
	hostRe := regexp.MustCompile(`^(\s*)` + regexp.QuoteMeta(host) + `\s*=\s*\[`)
	start := -1
	indent := ""
	listIndent := ""
	for i, line := range lines {
		if m := hostRe.FindStringSubmatch(line); m != nil {
			start = i
			indent = m[1]
			listIndent = indent + "  "
			break
		}
	}
	if start < 0 {
		return "", errorf(ErrNotFound, "host %s is not in hostExtras", host)
	}
	end := -1
	depth := 0
	for i := start; i < len(lines); i++ {
		for _, r := range lines[i] {
			switch r {
			case '[':
				depth++
			case ']':
				depth--
			}
		}
		if i > start && depth <= 0 {
			end = i
			break
		}
		if i == start {
			// host = [ ]; on one line
			if depth <= 0 {
				end = i
				break
			}
		}
	}
	if end < 0 {
		return "", errorf(ErrInvalid, "host %s list in hostExtras is not closed", host)
	}

	ref := "features." + feature
	var kept []string
	found := false
	for i := start + 1; i < end; i++ {
		line := lines[i]
		if m := featureRefLine.FindStringSubmatch(line); m != nil && m[1] == feature {
			found = true
			if enable {
				kept = append(kept, line) // keep existing formatting
			}
			continue
		}
		kept = append(kept, line)
	}
	if enable && !found {
		kept = append(kept, listIndent+ref)
	}
	if !enable && !found {
		return content, nil
	}

	var b strings.Builder
	for i := 0; i <= start; i++ {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(lines[i])
	}
	// One-line empty list: host = [ ]; → expand when enabling
	if start == end {
		if !enable {
			return content, nil
		}
		open := lines[start]
		// replace trailing ]; or ] with multiline
		idx := strings.LastIndex(open, "]")
		if idx < 0 {
			return "", errorf(ErrInvalid, "host %s list in hostExtras is not closed", host)
		}
		prefix := strings.TrimRight(open[:idx], " \t")
		b.Reset()
		for i := 0; i < start; i++ {
			if i > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(lines[i])
		}
		if start > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(prefix)
		b.WriteByte('\n')
		b.WriteString(listIndent + ref)
		b.WriteByte('\n')
		b.WriteString(indent + "];")
		for i := end + 1; i < len(lines); i++ {
			b.WriteByte('\n')
			b.WriteString(lines[i])
		}
		return b.String(), nil
	}
	for _, line := range kept {
		b.WriteByte('\n')
		b.WriteString(line)
	}
	b.WriteByte('\n')
	b.WriteString(lines[end])
	for i := end + 1; i < len(lines); i++ {
		b.WriteByte('\n')
		b.WriteString(lines[i])
	}
	return b.String(), nil
}
