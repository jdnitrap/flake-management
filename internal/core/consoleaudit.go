package core

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// AppendConsoleAudit writes one line to $NIXMGR_DATA/console-audit.log.
// No-op when DataDir is unset. Never records secret values.
func (s *Service) AppendConsoleAudit(action, detail string) {
	p := s.dataFile("console-audit.log")
	if p == "" {
		return
	}
	action = strings.TrimSpace(action)
	detail = strings.TrimSpace(detail)
	if action == "" {
		return
	}
	line := fmt.Sprintf("%s %s", time.Now().UTC().Format(time.RFC3339), action)
	if detail != "" {
		line += " " + detail
	}
	line += "\n"
	_ = ensureParent(p)
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o640)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line)
}

// ConsoleAuditLines returns the last n lines of console-audit.log.
func (s *Service) ConsoleAuditLines(n int) ([]string, error) {
	p := s.dataFile("console-audit.log")
	if p == "" {
		return []string{}, nil
	}
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	if n <= 0 {
		n = 100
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

// ExportAudit combines mesh audit.log and console-audit.log (oldest first within each, mesh then console).
func (s *Service) ExportAudit(n int) (string, error) {
	if n <= 0 {
		n = 200
	}
	var b strings.Builder
	b.WriteString("# mesh audit\n")
	if s.MeshSecrets != nil && s.MeshSecrets.Enabled() {
		lines, err := s.MeshSecrets.AuditLines(n)
		if err != nil {
			return "", err
		}
		for _, l := range lines {
			b.WriteString(l)
			b.WriteByte('\n')
		}
	}
	b.WriteString("# console audit\n")
	clines, err := s.ConsoleAuditLines(n)
	if err != nil {
		return "", err
	}
	for _, l := range clines {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	return b.String(), nil
}
