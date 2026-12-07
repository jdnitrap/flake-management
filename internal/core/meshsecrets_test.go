package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMeshSecretsDisabled(t *testing.T) {
	m := OpenMeshSecrets("")
	st := m.Status()
	if st.Enabled || st.Healthy {
		t.Fatalf("%+v", st)
	}
	isErr(t, m.PutSecret("common", "", "x", "v"), ErrInvalid)
}

func TestMeshSecretsCRUD(t *testing.T) {
	dir := t.TempDir()
	m := OpenMeshSecrets(dir)

	ok(t, m.PutSecret("common", "", "wifi", "secret-wifi"))
	ok(t, m.PutSecret("host", "ilenovo", "api", "host-api"))
	ok(t, m.PutToken("ilenovo", "tok-ilenovo"))

	st := m.Status()
	if !st.Enabled || !st.Healthy || st.Dir != dir {
		t.Fatalf("%+v", st)
	}
	if len(st.Common) != 1 || st.Common[0] != "wifi" {
		t.Fatalf("common: %v", st.Common)
	}
	if len(st.Hosts["ilenovo"]) != 1 || st.Hosts["ilenovo"][0] != "api" {
		t.Fatalf("hosts: %v", st.Hosts)
	}
	if len(st.Tokens) != 1 || st.Tokens[0] != "ilenovo" {
		t.Fatalf("tokens: %v", st.Tokens)
	}

	v, err := m.GetSecret("common", "", "wifi")
	if err != nil || v != "secret-wifi" {
		t.Fatalf("get: %q %v", v, err)
	}
	v, err = m.GetSecret("host", "ilenovo", "api")
	if err != nil || v != "host-api" {
		t.Fatalf("get host: %q %v", v, err)
	}

	fi, err := os.Stat(filepath.Join(dir, "secrets", "common", "wifi"))
	if err != nil || fi.Mode().Perm() != 0o640 {
		t.Fatalf("secret mode: %v %v", fi, err)
	}
	fi, err = os.Stat(filepath.Join(dir, "tokens", "ilenovo"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("token mode: %v %v", fi, err)
	}

	ok(t, m.DeleteSecret("common", "", "wifi"))
	isErr(t, func() error { _, err := m.GetSecret("common", "", "wifi"); return err }(), ErrNotFound)
	ok(t, m.DeleteToken("ilenovo"))
	st = m.Status()
	if len(st.Tokens) != 0 || len(st.Common) != 0 {
		t.Fatalf("after delete: %+v", st)
	}
	lines, err := m.AuditLines(20)
	if err != nil || len(lines) < 4 {
		t.Fatalf("audit: %v %v", lines, err)
	}
	for _, l := range lines {
		if strings.Contains(l, "secret-wifi") || strings.Contains(l, "tok-ilenovo") {
			t.Fatalf("audit leaked value: %q", l)
		}
	}

	isErr(t, m.PutSecret("other", "", "x", "v"), ErrInvalid)
	isErr(t, m.PutSecret("common", "", "../x", "v"), ErrInvalid)
	isErr(t, m.PutToken("Bad", "t"), ErrInvalid)
	isErr(t, m.PutSecret("common", "", "x", ""), ErrInvalid)
}
