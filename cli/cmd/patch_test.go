package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tempFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func wantContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("%s contains %q, want %q", filepath.Base(path), got, want)
	}
}

func TestRestoreNames(t *testing.T) {
	mappings := []nameMapping{{"calculateTax", "func_1"}, {"müşteri", "var_1"}, {"total", "var_10"}}
	got := restoreNames("func func_1(var_1 int) { var_10 := var_1; helper_func_1() }", mappings)
	want := "func calculateTax(müşteri int) { total := müşteri; helper_func_1() }"
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func TestPatchKeepsABackup(t *testing.T) {
	file := tempFile(t, "old\r\ncode\r\n")
	for i, wantBackup := range []string{file + ".bak", file + ".bak1"} {
		written, backup, err := writePatch(file, "new\ncode", 0)
		if err != nil || written != file || backup != wantBackup {
			t.Fatalf("round %d: %q, %q, %v", i, written, backup, err)
		}
	}
	wantContent(t, file, "new\r\ncode\r\n")
	wantContent(t, file+".bak", "old\r\ncode\r\n")
}

func TestPatchWithRedactedSecretsDoesNotTouchTheOriginal(t *testing.T) {
	file := tempFile(t, "key := \"real\"\n")
	written, backup, err := writePatch(file, "key := \"REDACTED\"", 1)
	if err != nil || filepath.Base(written) != "main.fixed.go" || backup != "" {
		t.Fatalf("%q, %q, %v", written, backup, err)
	}
	wantContent(t, file, "key := \"real\"\n")
	wantContent(t, written, "key := \"REDACTED\"\n")
}

func TestSharingNeedsAClearYes(t *testing.T) {
	for answer, shared := range map[string]bool{"y\n": true, "YES\r\n": true, "n\n": false, "\n": false, "": false, "maybe\n": false} {
		if err := confirm(strings.NewReader(answer), "Share?"); (err == nil) != shared {
			t.Errorf("answer %q: %v", answer, err)
		}
	}
}

func TestExtractLines(t *testing.T) {
	const source = "a\nb\nc\nd"
	for spec, want := range map[string]string{"2-3": "b\nc", "4": "d", "3-99": "c\nd"} {
		if got, err := extractLines(source, spec); err != nil || got != want {
			t.Errorf("%s: %q, %v", spec, got, err)
		}
	}
	for _, spec := range []string{"0", "3-2", "9", "x", "1-y"} {
		if _, err := extractLines(source, spec); err == nil {
			t.Errorf("%s should be rejected", spec)
		}
	}
}
