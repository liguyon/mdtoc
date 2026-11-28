package cli_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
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
		reason     string
		args       []string
		stdinIsTTY bool
	}{
		{name: "missing file on terminal", stdinIsTTY: true, reason: "missing FILE"},
		{name: "multiple paths", args: []string{"first.md", "second.md"}, reason: "expected at most one FILE"},
		{name: "zero depth", args: []string{"-L", "0"}, reason: "depth must be at least 1"},
		{name: "negative depth", args: []string{"--depth=-1"}, reason: "depth must be at least 1"},
		{
			name:   "noninteger depth",
			args:   []string{"--depth=two"},
			reason: `invalid argument "two" for "-L, --depth" flag: must be an integer`,
		},
		{name: "missing depth value", args: []string{"-L"}, reason: "flag needs an argument: 'L' in -L"},
		{name: "unknown flag", args: []string{"--unknown"}, reason: "unknown flag: --unknown"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := runCLI(tt.args, unreadableInput{t}, nil, tt.stdinIsTTY)
			want := cliResult{code: 2, stderr: "mdtoc: " + tt.reason + "\nTry 'mdtoc --help'.\n"}
			if got != want {
				t.Errorf("Run = %+v, want %+v", got, want)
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
		want := cliResult{code: 1, stderr: fmt.Sprintf("mdtoc: %s: %v\n", path, syscall.ENOENT)}
		if got != want {
			t.Errorf("Run = %+v, want %+v", got, want)
		}
	})

	t.Run("read directory", func(t *testing.T) {
		t.Parallel()
		path := t.TempDir()
		got := runCLI([]string{path}, unreadableInput{t}, nil, false)
		want := cliResult{code: 1, stderr: fmt.Sprintf("mdtoc: %s: %v\n", path, syscall.EISDIR)}
		if got != want {
			t.Errorf("Run = %+v, want %+v", got, want)
		}
	})

	t.Run("read stdin", func(t *testing.T) {
		t.Parallel()
		got := runCLI(nil, iotest.ErrReader(errors.New("read failed")), nil, false)
		want := cliResult{code: 1, stderr: "mdtoc: <stdin>: read failed\n"}
		if got != want {
			t.Errorf("Run = %+v, want %+v", got, want)
		}
	})

	t.Run("read stdin with broken pipe", func(t *testing.T) {
		t.Parallel()
		err := fmt.Errorf("read failed: %w", syscall.EPIPE)
		got := runCLI(nil, iotest.ErrReader(err), nil, false)
		want := cliResult{code: 1, stderr: fmt.Sprintf("mdtoc: <stdin>: %v\n", err)}
		if got != want {
			t.Errorf("Run = %+v, want %+v", got, want)
		}
	})
}

func TestRunInvalidUTF8Warning(t *testing.T) {
	t.Parallel()

	const input = "# bad\xff\n"
	for _, name := range []string{"stdin", "file"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			label := "<stdin>"
			var args []string
			var stdin io.Reader = strings.NewReader(input)
			if name == "file" {
				label = filepath.Join(t.TempDir(), "invalid.md")
				if err := os.WriteFile(label, []byte(input), 0o600); err != nil {
					t.Fatal(err)
				}
				args = []string{label}
				stdin = unreadableInput{t}
			}
			got := runCLI(args, stdin, nil, false)
			want := cliResult{
				stdout: label + "\n`-- bad�      1-1\n",
				stderr: "mdtoc: " + label + ": warning: invalid UTF-8 replaced\n",
			}
			if got != want {
				t.Errorf("Run = %+v, want %+v", got, want)
			}
		})
	}
}

func TestRunStdoutWriteFailures(t *testing.T) {
	t.Parallel()

	for _, output := range []struct {
		name string
		args []string
	}{
		{name: "tree"},
		{name: "help", args: []string{"--help"}},
		{name: "version", args: []string{"--version"}},
	} {
		t.Run(output.name, func(t *testing.T) {
			t.Parallel()
			for _, failure := range []struct {
				name string
				err  error
				want cliResult
			}{
				{name: "broken pipe", err: syscall.EPIPE},
				{name: "wrapped broken pipe", err: fmt.Errorf("write failed: %w", syscall.EPIPE)},
				{
					name: "ordinary error",
					err:  errors.New("write failed"),
					want: cliResult{code: 1, stderr: "mdtoc: <stdout>: write failed\n"},
				},
			} {
				t.Run(failure.name, func(t *testing.T) {
					t.Parallel()
					var stderr bytes.Buffer
					code := cli.Run(output.args, strings.NewReader(headingInput), failingOutput{failure.err}, &stderr,
						func(string) string { return "" }, false)
					got := cliResult{code: code, stderr: stderr.String()}
					if got != failure.want {
						t.Errorf("Run = %+v, want %+v", got, failure.want)
					}
				})
			}
		})
	}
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
			for _, want := range []string{"mdtoc", "FILE", "--depth", "--ascii", "--dots", "--help", "--version"} {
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

type failingOutput struct{ err error }

func (w failingOutput) Write([]byte) (int, error) {
	return 0, w.err
}
