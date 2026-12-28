package sandbox

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func run(t *testing.T, timeout time.Duration, language, code string) *Result {
	t.Helper()
	result, err := NewRunner(true, timeout).Run(context.Background(), code, language)
	if errors.Is(err, ErrUnsupported) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestRunsEachLanguage(t *testing.T) {
	programs := map[string]string{
		"python":     `print("hi")`,
		"javascript": `console.log("hi")`,
		"typescript": `const s: string = "hi"; console.log(s)`,
		"go":         `fmt.Println("hi")`,
		"rust":       `println!("hi");`,
		"c":          "#include <stdio.h>\nint main(void) { puts(\"hi\"); return 0; }",
		"c++":        "#include <iostream>\nint main() { std::cout << \"hi\\n\"; }",
	}
	for language, code := range programs {
		t.Run(language, func(t *testing.T) {
			t.Parallel()
			if r := run(t, 10*time.Second, language, code); r.Stdout != "hi\n" || r.ExitCode != 0 || r.Error != "" {
				t.Fatalf("unexpected result: %+v", r)
			}
		})
	}
}

func TestReportsFailures(t *testing.T) {
	if r := run(t, 10*time.Second, "python", "import sys; print('x', file=sys.stderr); sys.exit(3)"); r.ExitCode != 3 || r.Stderr != "x\n" {
		t.Fatalf("unexpected result: %+v", r)
	}
	if r := run(t, 10*time.Second, "go", "this is not go"); r.Error != "Compilation failed" || r.Stderr == "" {
		t.Fatalf("unexpected result: %+v", r)
	}
}

func TestStopsEndlessPrograms(t *testing.T) {
	start := time.Now()
	r := run(t, 700*time.Millisecond, "python", "while True: pass")
	if !strings.Contains(r.Error, "Stopped") || time.Since(start) > 10*time.Second {
		t.Fatalf("took %s: %+v", time.Since(start), r)
	}
}

func TestLimitsOutput(t *testing.T) {
	r := run(t, 10*time.Second, "python", "print('x' * 1_000_000)")
	if len(r.Stdout) > maxOutput+100 || !strings.HasSuffix(r.Stdout, "[output truncated]") {
		t.Fatalf("kept %d bytes", len(r.Stdout))
	}
}

func TestServerSecretsAreNotVisible(t *testing.T) {
	t.Setenv("JWT_SECRET", "do-not-leak")
	if r := run(t, 10*time.Second, "python", "import os; print(dict(os.environ))"); strings.Contains(r.Stdout, "do-not-leak") {
		t.Fatal("the program can read the server's environment")
	}
}

func TestRefusesInsteadOfPretending(t *testing.T) {
	if _, err := NewRunner(false, time.Second).Run(context.Background(), "print(1)", "python"); !errors.Is(err, ErrDisabled) {
		t.Fatalf("got %v", err)
	}
	if _, err := NewRunner(true, time.Second).Run(context.Background(), "x", "cobol"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("got %v", err)
	}
}
