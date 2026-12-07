package core

import (
	"fmt"
	"strings"
)

// unifiedDiff is a simple line-oriented unified diff for preview (not git).
func unifiedDiff(path, before, after string) string {
	if before == after {
		return ""
	}
	a := splitLines(before)
	b := splitLines(after)
	// Common prefix / suffix.
	pre := 0
	for pre < len(a) && pre < len(b) && a[pre] == b[pre] {
		pre++
	}
	suf := 0
	for pre+suf < len(a) && pre+suf < len(b) && a[len(a)-1-suf] == b[len(b)-1-suf] {
		suf++
	}
	oldMid := a[pre : len(a)-suf]
	newMid := b[pre : len(b)-suf]
	ctx := 3
	startA := max(0, pre-ctx)
	startB := max(0, pre-ctx)
	endA := min(len(a), len(a)-suf+ctx)
	endB := min(len(b), len(b)-suf+ctx)

	var out strings.Builder
	fmt.Fprintf(&out, "--- a/%s\n+++ b/%s\n", path, path)
	oldCount := endA - startA
	newCount := endB - startB
	fmt.Fprintf(&out, "@@ -%d,%d +%d,%d @@\n", startA+1, oldCount, startB+1, newCount)
	for i := startA; i < pre; i++ {
		out.WriteByte(' ')
		out.WriteString(a[i])
		out.WriteByte('\n')
	}
	for _, line := range oldMid {
		out.WriteByte('-')
		out.WriteString(line)
		out.WriteByte('\n')
	}
	for _, line := range newMid {
		out.WriteByte('+')
		out.WriteString(line)
		out.WriteByte('\n')
	}
	for i := len(a) - suf; i < endA; i++ {
		out.WriteByte(' ')
		out.WriteString(a[i])
		out.WriteByte('\n')
	}
	return out.String()
}

func splitLines(s string) []string {
	if s == "" {
		return []string{}
	}
	lines := strings.Split(s, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}
