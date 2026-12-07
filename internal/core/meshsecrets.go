package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// MeshSecrets is the Design B filesystem store (secrets + per-host tokens).
// Dir empty disables the admin API.
type MeshSecrets struct {
	Dir string
}

var meshSecretName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)

// OpenMeshSecrets returns a store rooted at dir. Empty dir means disabled.
func OpenMeshSecrets(dir string) *MeshSecrets {
	return &MeshSecrets{Dir: strings.TrimSpace(dir)}
}

func (m *MeshSecrets) Enabled() bool { return m != nil && m.Dir != "" }

// MeshSecretsStatus is GET /api/mesh-secrets (names only, never values).
type MeshSecretsStatus struct {
	Enabled      bool                `json:"enabled"`
	Dir          string              `json:"dir,omitempty"`
	Healthy      bool                `json:"healthy"`
	Error        string              `json:"error,omitempty"`
	Common       []string            `json:"common"`
	Hosts        map[string][]string `json:"hosts"`
	Tokens       []string            `json:"tokens"` // hostnames that have a token file
	ExpiringSoon []string            `json:"expiringSoon,omitempty"` // within 14 days
	Expired      []string            `json:"expired,omitempty"`
	Audit        []string            `json:"audit,omitempty"` // last audit.log lines (no secret values)
}

type tokenMetaFile struct {
	Hosts map[string]tokenMeta `json:"hosts"`
}

type tokenMeta struct {
	Expires string `json:"expires"` // RFC3339
}

func (m *MeshSecrets) Status() MeshSecretsStatus {
	st := MeshSecretsStatus{Common: []string{}, Hosts: map[string][]string{}, Tokens: []string{}}
	if !m.Enabled() {
		return st
	}
	st.Enabled, st.Dir = true, m.Dir
	fi, err := os.Stat(m.Dir)
	if err != nil {
		st.Error = err.Error()
		return st
	}
	if !fi.IsDir() {
		st.Error = m.Dir + " is not a directory"
		return st
	}
	st.Healthy = true
	st.Common, _ = m.listNames(filepath.Join(m.Dir, "secrets", "common"))
	hostsDir := filepath.Join(m.Dir, "secrets", "hosts")
	entries, err := os.ReadDir(hostsDir)
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() || !machineName.MatchString(e.Name()) {
				continue
			}
			names, _ := m.listNames(filepath.Join(hostsDir, e.Name()))
			st.Hosts[e.Name()] = names
		}
	}
	tokDir := filepath.Join(m.Dir, "tokens")
	entries, err = os.ReadDir(tokDir)
	if err == nil {
		for _, e := range entries {
			if e.IsDir() || e.Name() == "_meta.json" || !machineName.MatchString(e.Name()) {
				continue
			}
			st.Tokens = append(st.Tokens, e.Name())
		}
		slices.Sort(st.Tokens)
	}
	st.ExpiringSoon, st.Expired = m.tokenExpiryLists(time.Now())
	st.Audit, _ = m.AuditLines(20)
	return st
}

func (m *MeshSecrets) tokenMetaPath() string {
	return filepath.Join(m.Dir, "tokens", "_meta.json")
}

func (m *MeshSecrets) readTokenMeta() tokenMetaFile {
	f := tokenMetaFile{Hosts: map[string]tokenMeta{}}
	if !m.Enabled() {
		return f
	}
	b, err := os.ReadFile(m.tokenMetaPath())
	if err != nil {
		return f
	}
	_ = json.Unmarshal(b, &f)
	if f.Hosts == nil {
		f.Hosts = map[string]tokenMeta{}
	}
	return f
}

func (m *MeshSecrets) writeTokenMeta(f tokenMetaFile) error {
	if err := os.MkdirAll(filepath.Dir(m.tokenMetaPath()), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return writeAtomic(m.tokenMetaPath(), b)
}

func (m *MeshSecrets) tokenExpiryLists(now time.Time) (soon, expired []string) {
	meta := m.readTokenMeta()
	soonCut := now.Add(14 * 24 * time.Hour)
	for host, tm := range meta.Hosts {
		if tm.Expires == "" {
			continue
		}
		exp, err := time.Parse(time.RFC3339, tm.Expires)
		if err != nil {
			continue
		}
		switch {
		case !exp.After(now):
			expired = append(expired, host)
		case !exp.After(soonCut):
			soon = append(soon, host)
		}
	}
	slices.Sort(soon)
	slices.Sort(expired)
	return soon, expired
}

func (m *MeshSecrets) auditPath() string {
	if !m.Enabled() {
		return ""
	}
	return filepath.Join(m.Dir, "audit.log")
}

// appendAudit writes one line: timestamp action path (never a secret value).
func (m *MeshSecrets) appendAudit(action, rel string) {
	p := m.auditPath()
	if p == "" {
		return
	}
	line := fmt.Sprintf("%s %s %s\n", time.Now().UTC().Format(time.RFC3339), action, rel)
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o640)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line)
}

// AuditLines returns the last n non-empty lines of audit.log (oldest first among those).
func (m *MeshSecrets) AuditLines(n int) ([]string, error) {
	if err := m.require(); err != nil {
		return nil, err
	}
	if n <= 0 {
		n = 20
	}
	b, err := os.ReadFile(m.auditPath())
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	raw := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	var lines []string
	for _, l := range raw {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines, nil
}

func (m *MeshSecrets) listNames(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []string{}, nil
		}
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !meshSecretName.MatchString(e.Name()) {
			continue
		}
		names = append(names, e.Name())
	}
	slices.Sort(names)
	return names, nil
}

func (m *MeshSecrets) require() error {
	if !m.Enabled() {
		return errorf(ErrInvalid, "mesh secrets are disabled (set NIXMGR_MESH_SECRETS_DIR)")
	}
	return nil
}

func (m *MeshSecrets) secretPath(scope, host, name string) (string, error) {
	if err := m.require(); err != nil {
		return "", err
	}
	if !meshSecretName.MatchString(name) {
		return "", errorf(ErrInvalid, "invalid secret name %q", name)
	}
	switch scope {
	case "common":
		return filepath.Join(m.Dir, "secrets", "common", name), nil
	case "host":
		if !machineName.MatchString(host) {
			return "", errorf(ErrInvalid, "invalid machine name %q", host)
		}
		return filepath.Join(m.Dir, "secrets", "hosts", host, name), nil
	default:
		return "", errorf(ErrInvalid, "scope must be common or host, not %q", scope)
	}
}

func (m *MeshSecrets) tokenPath(host string) (string, error) {
	if err := m.require(); err != nil {
		return "", err
	}
	if !machineName.MatchString(host) {
		return "", errorf(ErrInvalid, "invalid machine name %q", host)
	}
	return filepath.Join(m.Dir, "tokens", host), nil
}

// GetSecret returns one secret's value (admin).
func (m *MeshSecrets) GetSecret(scope, host, name string) (string, error) {
	p, err := m.secretPath(scope, host, name)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", errorf(ErrNotFound, "no secret %s", name)
	}
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// PutSecret writes a secret (mode 0640).
func (m *MeshSecrets) PutSecret(scope, host, name, value string) error {
	p, err := m.secretPath(scope, host, name)
	if err != nil {
		return err
	}
	if value == "" {
		return errorf(ErrInvalid, "a secret value is required")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return err
	}
	if err := writeFileMode(p, []byte(value), 0o640); err != nil {
		return err
	}
	rel := "secrets/common/" + name
	if scope == "host" {
		rel = "secrets/hosts/" + host + "/" + name
	}
	m.appendAudit("put", rel)
	return nil
}

// DeleteSecret removes one secret file.
func (m *MeshSecrets) DeleteSecret(scope, host, name string) error {
	p, err := m.secretPath(scope, host, name)
	if err != nil {
		return err
	}
	if err := os.Remove(p); errors.Is(err, fs.ErrNotExist) {
		return errorf(ErrNotFound, "no secret %s", name)
	} else if err != nil {
		return err
	}
	rel := "secrets/common/" + name
	if scope == "host" {
		rel = "secrets/hosts/" + host + "/" + name
	}
	m.appendAudit("delete", rel)
	return nil
}

// PutToken writes a host bearer token (mode 0600). expires is optional RFC3339;
// when empty, defaults to 90 days from now so expiry lists stay useful.
func (m *MeshSecrets) PutToken(host, token string, expires ...time.Time) error {
	p, err := m.tokenPath(host)
	if err != nil {
		return err
	}
	token = strings.TrimSpace(token)
	if token == "" || strings.ContainsAny(token, "\r\n\x00") {
		return errorf(ErrInvalid, "paste the token alone, one line")
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	if err := writeFileMode(p, []byte(token+"\n"), 0o600); err != nil {
		return err
	}
	exp := time.Now().UTC().Add(90 * 24 * time.Hour)
	if len(expires) > 0 && !expires[0].IsZero() {
		exp = expires[0].UTC()
	}
	meta := m.readTokenMeta()
	meta.Hosts[host] = tokenMeta{Expires: exp.Format(time.RFC3339)}
	_ = m.writeTokenMeta(meta)
	m.appendAudit("put", "tokens/"+host)
	return nil
}

// DeleteToken removes a host token file.
func (m *MeshSecrets) DeleteToken(host string) error {
	p, err := m.tokenPath(host)
	if err != nil {
		return err
	}
	if err := os.Remove(p); errors.Is(err, fs.ErrNotExist) {
		return errorf(ErrNotFound, "no token for %s", host)
	} else if err != nil {
		return err
	}
	meta := m.readTokenMeta()
	delete(meta.Hosts, host)
	_ = m.writeTokenMeta(meta)
	m.appendAudit("delete", "tokens/"+host)
	return nil
}

func writeFileMode(path string, data []byte, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
