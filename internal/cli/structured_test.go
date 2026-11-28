package cli_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"testing/iotest"
	"unicode/utf8"

	"github.com/liguyon/mdtoc/internal/cli"
)

func TestStructuredGuide(t *testing.T) {
	t.Parallel()

	const metadata = `{"schema_version":1,"source":{"kind":"file","path":"testdata/guide.md"},
		"line_count":20,"front_matter_lines":3,"preamble":null,"total_headings":5,"warnings":[],"headings":[`
	const guide = `{"title":"Guide","level":1,"start_line":4,"end_line":18,"parent_start_line":null}`
	const usage = `{"title":"Usage","level":1,"start_line":19,"end_line":20,"parent_start_line":null}`
	const deep = `{"title":"Deep start","level":3,"start_line":8,"end_line":12,"parent_start_line":4}`
	const levelTwoRows = `{"title":"Install","level":2,"start_line":13,"end_line":14,"parent_start_line":4},
		{"title":"Alt Heading","level":2,"start_line":15,"end_line":18,"parent_start_line":4},` + usage
	const full = guide + "," + deep + "," + levelTwoRows

	for _, tc := range []struct {
		name  string
		rows  string
		flags []string
	}{
		{name: "full", rows: full},
		{name: "short depth", flags: []string{"-L", "1"}, rows: guide + "," + usage},
		{name: "long depth", flags: []string{"--depth=1"}, rows: guide + "," + usage},
		{name: "filter by rank", flags: []string{"-L", "2"}, rows: guide + "," + levelTwoRows},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			args := append([]string{"--format=json"}, tc.flags...)
			args = append(args, "testdata/guide.md")
			assertStructured(t, runCLI(args, unreadableInput{t}, nil, true), metadata+tc.rows+"]}", "")
		})
	}
}

const stdinResponse = `{"schema_version":1,"source":{"kind":"stdin","path":null},`

func TestStructuredDocumentBoundaries(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, input, fields string
		flags               []string
	}{
		{
			name: "empty",
			fields: `"line_count":0,"front_matter_lines":0,"preamble":null,
				"total_headings":0,"headings":[],"warnings":[]`,
		},
		{
			name: "only front matter", input: "---\ntitle: Example\n...",
			fields: `"line_count":3,"front_matter_lines":3,"preamble":null,
				"total_headings":0,"headings":[],"warnings":[]`,
		},
		{
			name: "only prose", input: "Opening line.\n\nClosing line.",
			fields: `"line_count":3,"front_matter_lines":0,"preamble":{"start_line":1,"end_line":3},
				"total_headings":0,"headings":[],"warnings":[]`,
		},
		{
			name: "filtered headings", input: "---\ntitle: Example\n---\nIntro.\n\n### Solo\nTail.\n",
			flags: []string{"-L", "1"},
			fields: `"line_count":7,"front_matter_lines":3,"preamble":{"start_line":4,"end_line":5},
				"total_headings":1,"headings":[],"warnings":[]`,
		},
		{
			name: "duplicate and untitled headings", input: "# Repeat\n##\n## Repeat\n# Repeat",
			fields: `"line_count":4,"front_matter_lines":0,"preamble":null,"total_headings":4,"warnings":[],"headings":[
				{"title":"Repeat","level":1,"start_line":1,"end_line":3,"parent_start_line":null},
				{"title":"(untitled)","level":2,"start_line":2,"end_line":2,"parent_start_line":1},
				{"title":"Repeat","level":2,"start_line":3,"end_line":3,"parent_start_line":1},
				{"title":"Repeat","level":1,"start_line":4,"end_line":4,"parent_start_line":null}]`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			args := append([]string{"--format=json"}, tc.flags...)
			got := runCLI(args, strings.NewReader(tc.input), nil, false)
			assertStructured(t, got, stdinResponse+tc.fields+"}", "")
		})
	}
}

func TestStructuredNormalization(t *testing.T) {
	t.Parallel()

	const input = "\ufeff---\ntitle: Example\n---\n# bad\xff\nTail.\n"
	const want = stdinResponse + `"line_count":5,"front_matter_lines":3,"preamble":null,"total_headings":1,
		"headings":[{"title":"bad�","level":1,"start_line":4,"end_line":5,"parent_start_line":null}],
		"warnings":["invalid_utf8_replaced"]}`
	for _, tc := range []struct{ name, newline string }{{"LF", "\n"}, {"CRLF", "\r\n"}, {"CR", "\r"}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			body := strings.ReplaceAll(input, "\n", tc.newline)
			got := runCLI([]string{"--format=json", "-"}, strings.NewReader(body), nil, true)
			assertStructured(t, got, want, "mdtoc: <stdin>: warning: invalid UTF-8 replaced\n")
		})
	}
}

func TestStructuredFormatSelection(t *testing.T) {
	t.Parallel()

	t.Run("tree compatibility", func(t *testing.T) {
		t.Parallel()
		assertSuccess(t, runCLI(nil, strings.NewReader(headingInput), nil, false), asciiTree)
		assertSuccess(t, runCLI([]string{"--format=tree"}, strings.NewReader(headingInput), nil, false), asciiTree)
		repeated := []string{"--format=json", "--format=tree"}
		assertSuccess(t, runCLI(repeated, strings.NewReader(headingInput), nil, false), asciiTree)
	})

	t.Run("locale and connectors", func(t *testing.T) {
		t.Parallel()
		env := map[string]string{"LC_ALL": "C.UTF-8"}
		got := runCLI([]string{"--format", "json"}, strings.NewReader(headingInput), env, false)
		const want = stdinResponse + `"line_count":1,"front_matter_lines":0,"preamble":null,"total_headings":1,
			"headings":[{"title":"Café","level":1,"start_line":1,"end_line":1,"parent_start_line":null}],"warnings":[]}`
		assertStructured(t, got, want, "")
		cLocale := map[string]string{"LC_ALL": "C"}
		assertSuccess(t, runCLI([]string{"--format=json"}, strings.NewReader(headingInput), cLocale, false), got.stdout)
		assertSuccess(t, runCLI([]string{"--format=json", "--ascii"}, strings.NewReader(headingInput), env, false), got.stdout)
	})

	t.Run("help and version", func(t *testing.T) {
		t.Parallel()
		help := runCLI([]string{"--format=json", "--help"}, unreadableInput{t}, nil, true)
		if help.code != 0 || help.stderr != "" || !strings.HasPrefix(help.stdout, "Usage: mdtoc") ||
			!strings.Contains(help.stdout, "--format") || !strings.Contains(help.stdout, "tree") ||
			!strings.Contains(help.stdout, "json") {
			t.Errorf("help = %+v, want text usage with the tree and json options", help)
		}
		assertSuccess(t, runCLI([]string{"--format=json", "--version"}, unreadableInput{t}, nil, true), "mdtoc (devel)\n")
	})

	t.Run("dot leaders", func(t *testing.T) {
		t.Parallel()
		plain := runCLI([]string{"--format=json"}, strings.NewReader(headingInput), nil, false)
		decodeStructured(t, plain, "")
		withDots := runCLI([]string{"--format=json", "--dots"}, strings.NewReader(headingInput), nil, false)
		assertSuccess(t, withDots, plain.stdout)
	})
}

func TestStructuredFailures(t *testing.T) {
	t.Parallel()

	t.Run("usage", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct{ flag, reason string }{
			{"--format=JSON", "JSON"},
			{"--format=yaml", "yaml"},
			{"--format=", "--format"},
			{"--format", "needs an argument"},
		} {
			got := runCLI([]string{tc.flag}, unreadableInput{t}, nil, false)
			if got.code != 2 || got.stdout != "" || !strings.HasPrefix(got.stderr, "mdtoc: ") ||
				!strings.Contains(got.stderr, tc.reason) || !strings.HasSuffix(got.stderr, "Try 'mdtoc --help'.\n") {
				t.Errorf("%s = %+v, want status 2, empty stdout, and a format usage diagnostic", tc.flag, got)
			}
		}
	})

	t.Run("input", func(t *testing.T) {
		t.Parallel()
		path := t.TempDir() + "/missing.md"
		got := runCLI([]string{"--format=json", path}, unreadableInput{t}, nil, false)
		want := cliResult{code: 1, stderr: "mdtoc: " + path + ": " + syscall.ENOENT.Error() + "\n"}
		if got != want {
			t.Errorf("file failure = %+v, want %+v", got, want)
		}
		got = runCLI([]string{"--format=json"}, iotest.ErrReader(errors.New("read failed")), nil, false)
		want = cliResult{code: 1, stderr: "mdtoc: <stdin>: read failed\n"}
		if got != want {
			t.Errorf("stdin failure = %+v, want %+v", got, want)
		}
	})

	t.Run("output", func(t *testing.T) {
		t.Parallel()
		var stderr bytes.Buffer
		code := cli.Run([]string{"--format=json"}, strings.NewReader(headingInput),
			failingOutput{errors.New("write failed")}, &stderr, func(string) string { return "" }, false)
		if code != 1 || stderr.String() != "mdtoc: <stdout>: write failed\n" {
			t.Errorf("write failure = (%d, %q), want status 1 and a stdout diagnostic", code, stderr.String())
		}
	})
}

func TestStructuredEscaping(t *testing.T) {
	t.Parallel()

	path := t.TempDir() + "/./Café \"quotes\"\\slash\tbad\xff\xfe\u2028\u2029.md"
	const title = "Café \"quotes\"\\slash <>&"
	// An inline code span keeps the backslash literal during title reduction.
	if err := os.WriteFile(path, []byte("# `"+title+"`\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := runCLI([]string{"--format=json", path}, unreadableInput{t}, nil, false)
	pathJSON, err := json.Marshal(strings.ToValidUTF8(path, "�"))
	if err != nil {
		t.Fatal(err)
	}
	const suffix = `},"line_count":1,"front_matter_lines":0,"preamble":null,"total_headings":1,
		"headings":[{"title":"Café \"quotes\"\\slash <>&","level":1,"start_line":1,"end_line":1,"parent_start_line":null}],
		"warnings":[]}`
	assertStructured(t, got, `{"schema_version":1,"source":{"kind":"file","path":`+string(pathJSON)+suffix, "")
	if !strings.Contains(got.stdout, `"title":"Café \"quotes\"\\slash \u003c\u003e\u0026"`) {
		t.Errorf("stdout = %q, want HTML escapes in the title", got.stdout)
	}
	if !strings.Contains(got.stdout, `\u2028\u2029.md"`) {
		t.Errorf("stdout = %q, want Unicode separator escapes in the path", got.stdout)
	}
}

func TestStructuredLongTitle(t *testing.T) {
	t.Parallel()

	tail := strings.Repeat("# Short\n", 100)
	args := []string{"--format=json"}
	short := runCLI(args, strings.NewReader("# x\n"+tail), nil, false)
	long := runCLI(args, strings.NewReader("# "+strings.Repeat("x", 4096)+"\n"+tail), nil, false)
	decodeStructured(t, short, "")
	decodeStructured(t, long, "")
	if delta := len(long.stdout) - len(short.stdout); delta != 4095 {
		t.Errorf("output grew by %d bytes, want 4095 bytes for the title alone", delta)
	}
}

func assertStructured(t *testing.T, got cliResult, wantJSON, wantStderr string) {
	t.Helper()
	actual := decodeStructured(t, got, wantStderr)
	var want map[string]any
	expected := json.NewDecoder(strings.NewReader(wantJSON))
	expected.UseNumber()
	if err := expected.Decode(&want); err != nil {
		t.Fatalf("invalid expected JSON: %v", err)
	}
	if !reflect.DeepEqual(actual, want) {
		t.Errorf("JSON = %s\nwant %s", got.stdout, wantJSON)
	}
}

func decodeStructured(t *testing.T, got cliResult, wantStderr string) map[string]any {
	t.Helper()
	if got.code != 0 || got.stderr != wantStderr {
		t.Fatalf("Run = (%d, %q, %q), want status 0 and stderr %q", got.code, got.stdout, got.stderr, wantStderr)
	}
	body, hasNewline := strings.CutSuffix(got.stdout, "\n")
	if !hasNewline || !utf8.ValidString(body) {
		t.Fatalf("stdout = %q, want UTF-8 JSON and a final newline", got.stdout)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, []byte(body)); err != nil || compact.String() != body {
		t.Fatalf("stdout = %q, want one compact JSON object: %v", got.stdout, err)
	}
	var result map[string]any
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&result); err != nil || result == nil {
		t.Fatalf("stdout = %q, want one JSON object: %v", got.stdout, err)
	}
	return result
}
