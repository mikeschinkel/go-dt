package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const deprecatedCaller = `package main

import (
	"fmt"

	"github.com/mikeschinkel/go-dt"
)

func main() {
	fp, err := dt.ParseFilepath("a/b")
	fmt.Println(fp, err)
	dp, err := dt.ParseDirPath("a")
	fmt.Println(dp, err)
	dps, err := dt.ParseDirPaths([]string{"a", "b"})
	fmt.Println(dps, err)
	ep, err := dt.ParseEntryPath("a")
	fmt.Println(ep, err)
	rf, err := dt.ParseRelFilepath("a/b")
	fmt.Println(rf, err)
	rd, err := dt.ParseRelDirPath("../a")
	fmt.Println(rd, err != nil)
}
`

const deprecatedCallerOutput = `a/b <nil>
a <nil>
[a b] <nil>
a <nil>
a/b <nil>
 true
`

// TestDeprecatedParsers_GoFix checks that a program calling each deprecated
// parser works, and that go fix moves every call to the Host version without
// changing what the program does.
func TestDeprecatedParsers_GoFix(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	gomod := "module example.com/caller\n\ngo 1.27.0\n\n" +
		"require github.com/mikeschinkel/go-dt v0.0.0\n\n" +
		"replace github.com/mikeschinkel/go-dt => \"" + filepath.ToSlash(root) + "\"\n"
	mainFile := filepath.Join(dir, "main.go")
	writeSource(t, filepath.Join(dir, "go.mod"), gomod)
	writeSource(t, mainFile, deprecatedCaller)

	if got := runGo(t, dir, "run", "."); got != deprecatedCallerOutput {
		t.Errorf("before go fix, the program printed %q, want %q", got, deprecatedCallerOutput)
	}
	runGo(t, dir, "fix", ".")
	fixed, err := os.ReadFile(mainFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Filepath", "DirPath", "DirPaths", "EntryPath", "RelFilepath", "RelDirPath"} {
		if strings.Contains(string(fixed), "dt.Parse"+name+"(") {
			t.Errorf("go fix left a call to Parse%s", name)
		}
		if !strings.Contains(string(fixed), "dt.ParseHost"+name+"(") {
			t.Errorf("go fix did not add a call to ParseHost%s", name)
		}
	}
	if got := runGo(t, dir, "run", "."); got != deprecatedCallerOutput {
		t.Errorf("after go fix, the program printed %q, want %q", got, deprecatedCallerOutput)
	}
}

func writeSource(t *testing.T, name, content string) {
	t.Helper()
	err := os.WriteFile(name, []byte(content), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

// runGo runs the go command in dir, outside any workspace, and returns what it
// prints to stdout.
func runGo(t *testing.T, dir string, args ...string) string {
	t.Helper()
	var stderr strings.Builder
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return string(out)
}
