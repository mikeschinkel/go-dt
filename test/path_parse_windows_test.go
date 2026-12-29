package test

import (
	"os"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// TestParseWindowsFilepath_LiteralPathsAgreeWithWindows checks the \\?\ rules
// against the running Windows: the parser accepts such a path exactly when
// Windows creates a file of that name through it.
func TestParseWindowsFilepath_LiteralPathsAgreeWithWindows(t *testing.T) {
	for _, name := range []string{"a", "a.", "a ", "NUL", "nul.txt", "COM1", "a?b", "a|b", `x\\a`, `x\..\a`, `x\.\a`, "a/b"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			err := os.Mkdir(dir+`\x`, 0o700)
			if err != nil {
				t.Fatal(err)
			}
			input := `\\?\` + dir + `\` + name
			created := os.WriteFile(input, nil, 0o600) == nil
			if created {
				// t.TempDir cannot remove some of these names itself.
				defer func() { _ = os.Remove(input) }()
			}
			_, err = dt.ParseWindowsFilepath(input, nil)
			if accepted := err == nil; accepted != created {
				t.Errorf("ParseWindowsFilepath(%q) accepted = %t (%v), but Windows created a file = %t", input, accepted, err, created)
			}
		})
	}
}
