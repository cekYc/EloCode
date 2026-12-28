// Package sandbox runs submitted code and reports what it printed.
//
// Programs get a time limit, an output limit, a temporary directory and none of
// the server's environment variables. They do NOT get their own filesystem or
// network: they run as the server's user. Only enable this where everyone who can
// sign in is trusted, until it runs programs in containers.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	compileTimeout = 30 * time.Second
	maxOutput      = 64 << 10 // bytes kept per stream
	maxConcurrent  = 2
)

var (
	ErrDisabled    = errors.New("running code is turned off on this server")
	ErrUnsupported = errors.New("language cannot be run")
)

type Result struct {
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	ExitCode        int    `json:"exitCode"`
	DurationMs      int64  `json:"durationMs"` // run time, without compiling
	Error           string `json:"error,omitempty"`
	SecretsRedacted int    `json:"secretsRedacted"`
}

type Runner struct {
	enabled bool
	timeout time.Duration
	slots   chan struct{}
}

// NewRunner returns a runner that stops programs after the given time.
func NewRunner(enabled bool, timeout time.Duration) *Runner {
	return &Runner{enabled: enabled, timeout: timeout, slots: make(chan struct{}, maxConcurrent)}
}

func (r *Runner) Enabled() bool { return r.enabled }

// toolchain describes how to run one language. Commands run inside the temporary
// directory; the first program of each list that is installed is used.
type toolchain struct {
	file    string
	wrap    func(code string) string // optional: turn a bare snippet into a program
	compile []string                 // optional
	run     []string
}

const binary = "program.exe" // the extension is required on Windows, harmless elsewhere

var toolchains = map[string]toolchain{
	"python":     {file: "main.py", run: []string{"python3|python", "-I", "main.py"}},
	"javascript": {file: "main.js", run: []string{"node", "main.js"}},
	"typescript": {file: "main.ts", run: []string{"node", "main.ts"}}, // Node strips the types
	"go": {
		file: "main.go",
		wrap: func(code string) string {
			if strings.Contains(code, "package ") {
				return code
			}
			return "package main\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n\nfunc main() {\n" + code + "\n}\n"
		},
		compile: []string{"go", "build", "-o", binary, "main.go"},
		run:     []string{"./" + binary},
	},
	"rust": {
		file: "main.rs",
		wrap: func(code string) string {
			if strings.Contains(code, "fn main(") {
				return code
			}
			return "fn main() {\n" + code + "\n}\n"
		},
		compile: []string{"rustc", "main.rs", "-o", binary},
		run:     []string{"./" + binary},
	},
	"c":   {file: "main.c", compile: []string{"gcc|cc|clang", "main.c", "-o", binary}, run: []string{"./" + binary}},
	"c++": {file: "main.cpp", compile: []string{"g++|c++|clang++", "main.cpp", "-o", binary}, run: []string{"./" + binary}},
}

// Run executes code in the given (normalized) language. A program that fails is a
// Result; an error means it could not be run at all.
func (r *Runner) Run(ctx context.Context, code, language string) (*Result, error) {
	if !r.enabled {
		return nil, ErrDisabled
	}
	tc, ok := toolchains[language]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupported, language)
	}

	select {
	case r.slots <- struct{}{}:
		defer func() { <-r.slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	dir, err := os.MkdirTemp("", "elocode-sandbox-*")
	if err != nil {
		return nil, fmt.Errorf("create sandbox directory: %w", err)
	}
	defer os.RemoveAll(dir)

	if tc.wrap != nil {
		code = tc.wrap(code)
	}
	if err := os.WriteFile(filepath.Join(dir, tc.file), []byte(code), 0o600); err != nil {
		return nil, fmt.Errorf("write source file: %w", err)
	}

	if tc.compile != nil {
		compiled, err := execute(ctx, dir, tc.compile, compileTimeout, compileEnv())
		if err != nil || compiled.ExitCode != 0 || compiled.Error != "" {
			if compiled != nil {
				compiled.Error = "Compilation failed"
			}
			return compiled, err
		}
	}
	return execute(ctx, dir, tc.run, r.timeout, runEnv())
}

func execute(ctx context.Context, dir string, command []string, timeout time.Duration, env []string) (*Result, error) {
	program, err := findProgram(dir, command[0])
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var stdout, stderr limitedBuffer
	cmd := exec.CommandContext(ctx, program, command[1:]...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	// Without this, a child process that keeps the output open would block us forever.
	cmd.WaitDelay = time.Second

	start := time.Now()
	err = cmd.Run()
	result := &Result{
		Stdout:     stdout.String(),
		Stderr:     stderr.String(),
		DurationMs: time.Since(start).Milliseconds(),
	}

	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		result.ExitCode = -1
		result.Error = fmt.Sprintf("Stopped: the program ran longer than %s", timeout)
	case errors.As(err, &exit):
		result.ExitCode = exit.ExitCode()
	case err != nil:
		return nil, fmt.Errorf("start %s: %w", filepath.Base(program), err)
	}
	return result, nil
}

func findProgram(dir, names string) (string, error) {
	if local, ok := strings.CutPrefix(names, "./"); ok {
		return filepath.Join(dir, local), nil
	}
	for name := range strings.SplitSeq(names, "|") {
		path, err := exec.LookPath(name)
		// Windows ships a fake python3 that only opens the Microsoft Store.
		if err == nil && !strings.Contains(path, `\WindowsApps\`) {
			return path, nil
		}
	}
	return "", fmt.Errorf("%w: %s is not installed on the server", ErrUnsupported, strings.ReplaceAll(names, "|", " or "))
}

// runEnv is what submitted programs see. The server's own environment holds
// database credentials and signing keys, so it is never passed on.
func runEnv() []string {
	return pick("PATH", "SystemRoot", "TEMP", "TMP", "TMPDIR", "LANG")
}

// compileEnv adds what compilers need to find their caches and linkers.
func compileEnv() []string {
	return append(runEnv(), pick("HOME", "USERPROFILE", "LOCALAPPDATA", "APPDATA", "ProgramData", "ProgramFiles",
		"ProgramFiles(x86)", "SystemDrive", "GOCACHE", "GOPATH", "GOROOT", "CARGO_HOME", "RUSTUP_HOME", "LIB", "INCLUDE")...)
}

func pick(names ...string) []string {
	var env []string
	for _, name := range names {
		if value, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+value)
		}
	}
	return env
}

// limitedBuffer keeps the first maxOutput bytes and drops the rest, so a program
// that prints forever cannot use up the server's memory.
type limitedBuffer struct {
	data      []byte
	truncated bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	room := maxOutput - len(b.data)
	b.truncated = b.truncated || len(p) > room
	b.data = append(b.data, p[:min(len(p), room)]...)
	return len(p), nil
}

func (b *limitedBuffer) String() string {
	out := strings.ToValidUTF8(string(b.data), "\uFFFD")
	if runtime.GOOS == "windows" {
		out = strings.ReplaceAll(out, "\r\n", "\n")
	}
	if b.truncated {
		out += "\n[output truncated]"
	}
	return out
}
