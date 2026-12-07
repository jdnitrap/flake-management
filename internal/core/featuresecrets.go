package core

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
)

// FeatureSecretsBindings maps a feature name to mesh-secret names it needs.
// Example: {"openssh":["host-key"],"wireguard":["wg0"]}
type FeatureSecretsBindings map[string][]string

func (s *Service) featureSecretsPath() (abs string, inRepo bool) {
	return s.preferDataElseRepo("feature-secrets.json", "manager/feature-secrets.json")
}

func (s *Service) readFeatureSecrets() (FeatureSecretsBindings, error) {
	abs, inRepo := s.featureSecretsPath()
	var raw []byte
	var err error
	if inRepo {
		content, _, err := s.Read(abs)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return FeatureSecretsBindings{}, nil
			}
			return nil, err
		}
		raw = []byte(content)
	} else {
		raw, err = os.ReadFile(abs)
		if err != nil {
			if os.IsNotExist(err) {
				return FeatureSecretsBindings{}, nil
			}
			return nil, err
		}
	}
	out := FeatureSecretsBindings{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, errorf(ErrInvalid, "feature-secrets.json: %v", err)
	}
	if out == nil {
		out = FeatureSecretsBindings{}
	}
	return out, nil
}

func (s *Service) writeFeatureSecrets(b FeatureSecretsBindings) error {
	if b == nil {
		b = FeatureSecretsBindings{}
	}
	raw, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	abs, inRepo := s.featureSecretsPath()
	if inRepo {
		_, hash, _ := s.Read(abs)
		_, err := s.Write(abs, string(raw), hash)
		return err
	}
	if err := ensureParent(abs); err != nil {
		return err
	}
	return writeAtomic(abs, raw)
}

// ListBindings returns feature → required mesh secret names.
func (s *Service) ListBindings() (FeatureSecretsBindings, error) {
	return s.readFeatureSecrets()
}

// SetBindings replaces the whole bindings map.
func (s *Service) SetBindings(b FeatureSecretsBindings) error {
	clean := FeatureSecretsBindings{}
	for feat, names := range b {
		feat = strings.TrimSpace(feat)
		if !moduleName.MatchString(feat) {
			return errorf(ErrInvalid, "invalid feature name %q", feat)
		}
		var kept []string
		seen := map[string]bool{}
		for _, n := range names {
			n = strings.TrimSpace(n)
			if n == "" {
				continue
			}
			if !meshSecretName.MatchString(n) {
				return errorf(ErrInvalid, "invalid secret name %q for feature %s", n, feat)
			}
			if seen[n] {
				continue
			}
			seen[n] = true
			kept = append(kept, n)
		}
		slices.Sort(kept)
		clean[feat] = kept
	}
	return s.writeFeatureSecrets(clean)
}

// MissingSecrets returns mesh secret names bound to the host's enabled features
// that are not present in common or that host's mesh store.
func (s *Service) MissingSecrets(host string) ([]string, error) {
	if !machineName.MatchString(host) {
		return nil, errorf(ErrInvalid, "invalid machine name %q", host)
	}
	bindings, err := s.readFeatureSecrets()
	if err != nil {
		return nil, err
	}
	feats, err := s.parseHostExtras()
	if err != nil {
		return nil, err
	}
	need := map[string]bool{}
	for _, f := range feats[host] {
		for _, sec := range bindings[f] {
			need[sec] = true
		}
	}
	if len(need) == 0 {
		return []string{}, nil
	}
	have := map[string]bool{}
	if s.MeshSecrets != nil && s.MeshSecrets.Enabled() {
		st := s.MeshSecrets.Status()
		for _, n := range st.Common {
			have[n] = true
		}
		for _, n := range st.Hosts[host] {
			have[n] = true
		}
	}
	var missing []string
	for n := range need {
		if !have[n] {
			missing = append(missing, n)
		}
	}
	slices.Sort(missing)
	return missing, nil
}
