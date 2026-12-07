package core

import (
	"os"
	"path/filepath"
)

// dataDir returns NIXMGR_DATA when Jobs was configured with it.
func (s *Service) dataDir() string {
	if s == nil || s.Jobs == nil {
		return ""
	}
	return s.Jobs.DataDir
}

// dataFile is a path under NIXMGR_DATA, or "" when DataDir is unset.
func (s *Service) dataFile(name string) string {
	if d := s.dataDir(); d != "" {
		return filepath.Join(d, name)
	}
	return ""
}

// preferDataElseRepo returns a dataDir path when set, else a repo-relative path
// for dendritic fleets that keep console JSON under manager/.
func (s *Service) preferDataElseRepo(dataName, repoRel string) (abs string, inRepo bool) {
	if p := s.dataFile(dataName); p != "" {
		return p, false
	}
	return repoRel, true
}

func ensureParent(path string) error {
	return os.MkdirAll(filepath.Dir(path), 0o700)
}
