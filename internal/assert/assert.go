// Package assert provides test snapshot assertions for merit.
package assert

import (
	"fmt"
	"strings"
	"testing"
)

// Prints compares v.String() against want after dedenting want and stripping its outer blank lines.
// Unlike want, v.String() is checked verbatim (including trailing spaces and trailing newline).
func Prints(t testing.TB, v fmt.Stringer, want string) {
	t.Helper()
	got := strings.ReplaceAll(v.String(), "\r\n", "\n")
	exp := normalizeWant(want)
	if exp != "" {
		exp += "\n"
	}
	if got != exp {
		t.Errorf("text mismatch:\n--- want ---\n%q\n--- got ---\n%q", exp, got)
	}
}

func normalizeWant(s string) string {
	lines := strings.Split(strings.ReplaceAll(dedent(s), "\r\n", "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	start, end := 0, len(lines)
	for start < end && lines[start] == "" {
		start++
	}
	for end > start && lines[end-1] == "" {
		end--
	}
	return strings.Join(lines[start:end], "\n")
}

func dedent(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	var prefix string
	found := false
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		if !found {
			prefix, found = indent, true
			continue
		}
		n := min(len(prefix), len(indent))
		i := 0
		for i < n && prefix[i] == indent[i] {
			i++
		}
		prefix = prefix[:i]
	}
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			lines[i] = ""
			continue
		}
		lines[i] = strings.TrimPrefix(line, prefix)
	}
	return strings.Join(lines, "\n")
}
