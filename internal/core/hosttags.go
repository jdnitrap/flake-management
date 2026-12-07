package core

import (
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
)

// HostTags is host → tags. Tags are for UI filtering; Colmena also expands @tag
// (except @fleet) via this file when submitting a colmena job.
type HostTags map[string][]string

var tagName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,62}$`)

const hostTagsRel = "manager/host-tags.json"

func (s *Service) readHostTags() (HostTags, error) {
	content, _, err := s.Read(hostTagsRel)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return HostTags{}, nil
		}
		return nil, err
	}
	out := HostTags{}
	if err := json.Unmarshal([]byte(content), &out); err != nil {
		return nil, errorf(ErrInvalid, "host-tags.json: %v", err)
	}
	if out == nil {
		out = HostTags{}
	}
	return out, nil
}

func (s *Service) writeHostTags(t HostTags) error {
	if t == nil {
		t = HostTags{}
	}
	raw, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	_, hash, _ := s.Read(hostTagsRel)
	_, err = s.Write(hostTagsRel, string(raw), hash)
	return err
}

// ListTags returns the host→tags map.
func (s *Service) ListTags() (HostTags, error) {
	return s.readHostTags()
}

// SetHostTags replaces tags for one host (empty clears).
func (s *Service) SetHostTags(host string, tags []string) error {
	if !machineName.MatchString(host) {
		return errorf(ErrInvalid, "invalid machine name %q", host)
	}
	clean := make([]string, 0, len(tags))
	seen := map[string]bool{}
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if !tagName.MatchString(t) {
			return errorf(ErrInvalid, "invalid tag %q", t)
		}
		if seen[t] {
			continue
		}
		seen[t] = true
		clean = append(clean, t)
	}
	slices.Sort(clean)
	all, err := s.readHostTags()
	if err != nil {
		return err
	}
	if len(clean) == 0 {
		delete(all, host)
	} else {
		all[host] = clean
	}
	return s.writeHostTags(all)
}

// SetAllHostTags replaces the whole map (PUT body).
func (s *Service) SetAllHostTags(t HostTags) error {
	clean := HostTags{}
	for host, tags := range t {
		if !machineName.MatchString(host) {
			return errorf(ErrInvalid, "invalid machine name %q", host)
		}
		kept := make([]string, 0, len(tags))
		seen := map[string]bool{}
		for _, tag := range tags {
			tag = strings.TrimSpace(tag)
			if tag == "" {
				continue
			}
			if !tagName.MatchString(tag) {
				return errorf(ErrInvalid, "invalid tag %q", tag)
			}
			if seen[tag] {
				continue
			}
			seen[tag] = true
			kept = append(kept, tag)
		}
		slices.Sort(kept)
		if len(kept) > 0 {
			clean[host] = kept
		}
	}
	return s.writeHostTags(clean)
}

// HostsByTag returns hosts that carry tag.
func (s *Service) HostsByTag(tag string) ([]string, error) {
	tag = strings.TrimSpace(tag)
	if strings.HasPrefix(tag, "@") {
		tag = tag[1:]
	}
	if !tagName.MatchString(tag) {
		return nil, errorf(ErrInvalid, "invalid tag %q", tag)
	}
	all, err := s.readHostTags()
	if err != nil {
		return nil, err
	}
	var hosts []string
	for h, tags := range all {
		if slices.Contains(tags, tag) {
			hosts = append(hosts, h)
		}
	}
	slices.Sort(hosts)
	return hosts, nil
}

// ExpandColmenaTargets expands @tag (except @fleet) using manager/host-tags.json.
// Plain hostnames and @fleet pass through.
func (s *Service) ExpandColmenaTargets(targets []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	add := func(h string) {
		if h == "" || seen[h] {
			return
		}
		seen[h] = true
		out = append(out, h)
	}
	for _, t := range targets {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if !strings.HasPrefix(t, "@") || t == "@fleet" {
			add(t)
			continue
		}
		hosts, err := s.HostsByTag(t)
		if err != nil {
			return nil, err
		}
		if len(hosts) == 0 {
			// No UI tags: leave @tag for Colmena’s own tag selector.
			add(t)
			continue
		}
		for _, h := range hosts {
			add(h)
		}
	}
	return out, nil
}
