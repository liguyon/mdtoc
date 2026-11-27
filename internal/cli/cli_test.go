package cli_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/liguyon/mdtoc/internal/cli"
)

const (
	headingInput = "# Café\n"
	utf8Tree     = "<stdin>\n└── Café      1-1\n"
	asciiTree    = "<stdin>\n`-- Café      1-1\n"
)

func TestRunInputSelection(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name       string
		args       []string
		stdinIsTTY bool
	}{
		{name: "implicit piped stdin"},
		{name: "explicit piped stdin", args: []string{"-"}},
		{name: "explicit terminal stdin", args: []string{"-"}, stdinIsTTY: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := runCLI(tt.args, strings.NewReader(headingInput), nil, tt.stdinIsTTY)
			assertSuccess(t, got, asciiTree)
		})
	}

	t.Run("file takes precedence over stdin", func(t *testing.T) {
		t.Parallel()
		path := t.TempDir() + "/./guide.md"
		if err := os.WriteFile(path, []byte("# From file\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		got := runCLI([]string{path}, unreadableInput{t}, nil, false)
		assertSuccess(t, got, path+"\n`-- From file      1-1\n")
	})

	t.Run("display sanitizes filename", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		path := filepath.Join(dir, "guide\nwith\tbreaks\u2028and\u2029bad\xff.md")
		if err := os.WriteFile(path, []byte("ordinary paragraph\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		got := runCLI([]string{path}, unreadableInput{t}, nil, true)
		assertSuccess(t, got, filepath.Join(dir, "guide with breaks and bad�.md")+"\n")
	})
}

func TestRunUsageErrors(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name       string
		args       []string
		stdinIsTTY bool
	}{
		{name: "missing file on terminal", stdinIsTTY: true},
		{name: "multiple paths", args: []string{"first.md", "second.md"}},
		{name: "zero depth", args: []string{"-L", "0"}},
		{name: "negative depth", args: []string{"--depth=-1"}},
		{name: "noninteger depth", args: []string{"--depth=two"}},
		{name: "missing depth value", args: []string{"-L"}},
		{name: "unknown flag", args: []string{"--unknown"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := runCLI(tt.args, unreadableInput{t}, nil, tt.stdinIsTTY)
			if got.code != 2 || got.stdout != "" || !strings.HasPrefix(got.stderr, "mdtoc:") {
				t.Fatalf("Run = %+v, want status 2, empty stdout, and an mdtoc diagnostic", got)
			}
			if tt.stdinIsTTY && !strings.Contains(got.stderr, "missing FILE") {
				t.Errorf("stderr = %q, want a missing FILE diagnostic", got.stderr)
			}
		})
	}
}

func TestRunPipelineFailures(t *testing.T) {
	t.Parallel()

	t.Run("open file", func(t *testing.T) {
		t.Parallel()
		path := filepath.Join(t.TempDir(), "missing.md")
		got := runCLI([]string{path}, unreadableInput{t}, nil, false)
		if got.code != 1 || got.stdout != "" {
			t.Errorf("Run = %+v, want status 1 and empty stdout", got)
		}
	})

	t.Run("read stdin", func(t *testing.T) {
		t.Parallel()
		got := runCLI(nil, iotest.ErrReader(errors.New("read failed")), nil, false)
		if got.code != 1 || got.stdout != "" {
			t.Errorf("Run = %+v, want status 1 and empty stdout", got)
		}
	})

	t.Run("write stdout", func(t *testing.T) {
		t.Parallel()
		code := cli.Run(nil, strings.NewReader(headingInput), failingOutput{}, io.Discard, func(string) string {
			return ""
		}, false)
		if code != 1 {
			t.Errorf("Run status = %d, want 1", code)
		}
	})
}

func TestRunPipelineAndDepth(t *testing.T) {
	t.Parallel()

	const input = "\ufeff---\r\n# Front matter\r\n---\r\n# Root\r\n### Deep\r\nTail"
	const full = "<stdin>\n└── Root          4-6\n    └── Deep      5-6\n"
	const filtered = "<stdin>\n└── Root      4-6\n"
	env := map[string]string{"LANG": "en_US.UTF-8"}

	for _, tt := range []struct {
		name string
		want string
		args []string
	}{
		{name: "omitted depth", want: full},
		{name: "above maximum heading level", args: []string{"-L", "7"}, want: full},
		{name: "short depth flag", args: []string{"-L", "2"}, want: filtered},
		{name: "long depth flag", args: []string{"--depth=2"}, want: filtered},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertSuccess(t, runCLI(tt.args, strings.NewReader(input), env, false), tt.want)
		})
	}
}

func TestRunLocale(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name string
		want string
		env  map[string]string
		args []string
	}{
		{name: "empty locale", want: asciiTree},
		{name: "C locale", env: map[string]string{"LANG": "C"}, want: asciiTree},
		{name: "POSIX locale", env: map[string]string{"LANG": "POSIX"}, want: asciiTree},
		{name: "LANG with hyphen", env: map[string]string{"LANG": "en_US.uTf-8"}, want: utf8Tree},
		{
			name: "LC_CTYPE UTF8 overrides LANG",
			env:  map[string]string{"LC_ALL": "", "LC_CTYPE": "en_US.UtF8", "LANG": "C"},
			want: utf8Tree,
		},
		{
			name: "LC_CTYPE non-UTF-8 overrides LANG",
			env:  map[string]string{"LC_CTYPE": "C", "LANG": "en_US.UTF-8"},
			want: asciiTree,
		},
		{
			name: "LC_ALL non-UTF-8 overrides LC_CTYPE",
			env:  map[string]string{"LC_ALL": "POSIX", "LC_CTYPE": "en_US.UTF-8", "LANG": "en_US.UTF-8"},
			want: asciiTree,
		},
		{
			name: "LC_ALL UTF-8 overrides LC_CTYPE",
			env:  map[string]string{"LC_ALL": "C.UTF-8", "LC_CTYPE": "C", "LANG": "C"},
			want: utf8Tree,
		},
		{
			name: "ASCII flag overrides UTF-8 locale",
			args: []string{"--ascii"},
			env:  map[string]string{"LC_ALL": "C.UTF-8"},
			want: asciiTree,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := runCLI(tt.args, strings.NewReader(headingInput), tt.env, false)
			assertSuccess(t, got, tt.want)
		})
	}
}

func TestRunHelpAndVersion(t *testing.T) {
	t.Parallel()

	for _, flag := range []string{"-h", "--help"} {
		t.Run(flag, func(t *testing.T) {
			t.Parallel()
			got := runCLI([]string{flag}, unreadableInput{t}, nil, true)
			if got.code != 0 || got.stderr != "" {
				t.Fatalf("Run = %+v, want status 0 and empty stderr", got)
			}
			for _, want := range []string{"mdtoc", "FILE", "--depth", "--ascii", "--help", "--version"} {
				if !strings.Contains(got.stdout, want) {
					t.Errorf("help output %q omits %q", got.stdout, want)
				}
			}
		})
	}

	for _, flag := range []string{"-V", "--version"} {
		t.Run(flag, func(t *testing.T) {
			t.Parallel()
			got := runCLI([]string{flag}, unreadableInput{t}, nil, true)
			assertSuccess(t, got, "mdtoc (devel)\n")
		})
	}
}

type cliResult struct {
	stdout, stderr string
	code           int
}

func runCLI(args []string, stdin io.Reader, env map[string]string, stdinIsTTY bool) cliResult {
	var stdout, stderr bytes.Buffer
	code := cli.Run(args, stdin, &stdout, &stderr, func(name string) string {
		return env[name]
	}, stdinIsTTY)
	return cliResult{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func assertSuccess(t *testing.T, got cliResult, stdout string) {
	t.Helper()
	if got.code != 0 || got.stdout != stdout || got.stderr != "" {
		t.Fatalf("Run = (%d, %q, %q), want (0, %q, empty stderr)", got.code, got.stdout, got.stderr, stdout)
	}
}

type unreadableInput struct {
	t *testing.T
}

func (r unreadableInput) Read([]byte) (int, error) {
	r.t.Fatal("unexpected read from stdin")
	return 0, io.EOF
}

type failingOutput struct{}

func (failingOutput) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}
