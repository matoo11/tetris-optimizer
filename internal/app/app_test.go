package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pieces.txt")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func run(args ...string) string {
	var out strings.Builder
	Run(append([]string{"tsquare"}, args...), &out)
	return out.String()
}

func TestRun(t *testing.T) {
	line := writeFile(t, "####\n....\n....\n....\n")
	bad := writeFile(t, "####\n....\n")
	answer := "AAAA\n....\n....\n....\n"

	tests := []struct {
		name string
		args []string
		want string
	}{
		{"just the file", []string{line}, answer},
		{"max big enough", []string{"-max", "4", line}, answer},
		{"max with equals sign", []string{"-max=10", line}, answer},
		{"max zero means no limit", []string{"-max", "0", line}, answer},
		{"max too small", []string{"-max", "3", line}, "ERROR\n"},
		{"max not a number", []string{"-max", "abc", line}, "ERROR\n"},
		{"max below zero", []string{"-max", "-1", line}, "ERROR\n"},
		{"max after the file", []string{line, "-max", "4"}, "ERROR\n"},
		{"unknown flag", []string{"-fast", line}, "ERROR\n"},
		{"no file", []string{}, "ERROR\n"},
		{"two files", []string{line, line}, "ERROR\n"},
		{"missing file", []string{"does-not-exist.txt"}, "ERROR\n"},
		{"bad file", []string{bad}, "ERROR\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := run(test.args...); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}
