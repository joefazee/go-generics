package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestEveryNoLineFailsWithItsError puts each "// no:" line of main.go back
// into the file, one at a time, builds it, and checks the "// error:" text.
func TestEveryNoLineFailsWithItsError(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(src), "\n")
	cases := 0
	for i, line := range lines {
		code, isNo := strings.CutPrefix(strings.TrimSpace(line), "// no: ")
		if !isNo {
			continue
		}
		want, hasErr := strings.CutPrefix(strings.TrimSpace(lines[i+1]), "// error: ")
		if !hasErr {
			t.Fatalf("line %d: a // no: line must be followed by an // error: line", i+1)
		}
		cases++
		t.Run(code, func(t *testing.T) {
			t.Parallel()
			changed := append([]string(nil), lines...)
			changed[i] = code
			dir := t.TempDir()
			write(t, filepath.Join(dir, "go.mod"), gomod)
			write(t, filepath.Join(dir, "main.go"), []byte(strings.Join(changed, "\n")))
			cmd := exec.Command("go", "build", "-o", os.DevNull, ".")
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("line %d compiled, but it should fail with %q", i+1, want)
			}
			if !strings.Contains(string(out), want) {
				t.Fatalf("line %d: want an error containing %q, got:\n%s", i+1, want, out)
			}
		})
	}
	if cases != 23 {
		t.Errorf("found %d // no: lines, want 23", cases)
	}
}

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
