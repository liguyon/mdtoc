package cli_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestPipelineGuideGoldens(t *testing.T) {
	t.Parallel()

	const path = "testdata/guide.md"
	env := map[string]string{"LC_ALL": "C.UTF-8"}
	for _, tt := range []struct {
		name string
		args []string
	}{
		{name: "utf8", args: []string{path}},
		{name: "ascii", args: []string{"--ascii", path}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			golden, err := os.ReadFile("testdata/guide." + tt.name + ".golden")
			if err != nil {
				t.Fatal(err)
			}
			root, rows, ok := strings.Cut(string(golden), "\n")
			if !ok || root != "guide.md" {
				t.Fatalf("golden root = %q, want guide.md followed by a newline", root)
			}
			assertSuccess(t, runCLI(tt.args, unreadableInput{t}, env, false), path+"\n"+rows)
		})
	}
}

func TestPipelineDotLeaders(t *testing.T) {
	t.Parallel()

	input := "# 漢字\n## Long\n" + strings.Repeat("\n", 7) + "# A\n"
	env := map[string]string{"LC_ALL": "C.UTF-8"}
	const root = "<stdin>\n"
	for _, tt := range []struct {
		name string
		want string
		args []string
	}{
		{
			name: "utf8",
			args: []string{"--dots"},
			want: root + "├── 漢字 .......... 1-9\n" +
				"│   └── Long ...... 2-9\n" +
				"└── A ........... 10-10\n",
		},
		{
			name: "ascii",
			args: []string{"--dots", "--ascii"},
			want: root + "|-- 漢字 .......... 1-9\n" +
				"|   `-- Long ...... 2-9\n" +
				"`-- A ........... 10-10\n",
		},
		{
			name: "depth limit",
			args: []string{"--dots", "--depth=1"},
			want: root + "├── 漢字 ...... 1-9\n" +
				"└── A ....... 10-10\n",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertSuccess(t, runCLI(tt.args, strings.NewReader(input), env, false), tt.want)
		})
	}

	t.Run("no headings", func(t *testing.T) {
		t.Parallel()
		assertSuccess(t, runCLI([]string{"--dots"}, strings.NewReader("Body text.\n"), env, false), root)
	})
}

func TestPipelineProperties(t *testing.T) {
	t.Parallel()

	env := map[string]string{"LC_ALL": "C.UTF-8"}
	for _, doc := range pipelineCorpus() {
		t.Run(doc.name, func(t *testing.T) {
			t.Parallel()

			t.Run("line endings", func(t *testing.T) {
				lf := runCLI(nil, strings.NewReader(doc.input), env, false)
				assertSuccess(t, lf, lf.stdout)
				crlf := strings.ReplaceAll(doc.input, "\n", "\r\n")
				assertSuccess(t, runCLI(nil, strings.NewReader(crlf), env, false), lf.stdout)
			})

			t.Run("depth filtering", func(t *testing.T) {
				checkDepthFiltering(t, doc, env)
			})
		})
	}
}

func checkDepthFiltering(t *testing.T, doc pipelineDocument, env map[string]string) {
	t.Helper()
	full := readPipelineRows(t, runCLI([]string{"--ascii"}, strings.NewReader(doc.input), env, false))
	if len(full) != len(doc.headings) {
		t.Fatalf("unlimited rows = %v, want %d headings", full, len(doc.headings))
	}
	for i, heading := range doc.headings {
		if full[i].title != heading.title || full[i].start != heading.start {
			t.Errorf("unlimited row %d = %+v, want title %q starting at %d", i+1, full[i], heading.title, heading.start)
		}
	}

	for limit := 1; limit <= 6; limit++ {
		t.Run(strconv.Itoa(limit), func(t *testing.T) {
			args := []string{"--ascii", "-L", strconv.Itoa(limit)}
			got := readPipelineRows(t, runCLI(args, strings.NewReader(doc.input), env, false))
			var want []pipelineRow
			for i, heading := range doc.headings {
				if heading.level <= limit {
					want = append(want, full[i])
				}
			}
			if !slices.Equal(got, want) {
				t.Errorf("rows = %v, want %v", got, want)
			}
		})
	}
}

type pipelineHeading struct {
	title        string
	level, start int
}

type pipelineDocument struct {
	name, input string
	headings    []pipelineHeading
}

func pipelineCorpus() []pipelineDocument {
	fixed := [...]pipelineDocument{
		{name: "empty"},
		{name: "body only", input: "Body text.\n\nMore text."},
		{
			name:     "H3 only",
			input:    "Intro.\n\n### Solo\n",
			headings: []pipelineHeading{{title: "Solo", level: 3, start: 3}},
		},
		{
			name:  "mixed levels and repeated titles",
			input: "# Same\n### Deep\n## Same\n## Same\n###### Deep\n# Same",
			headings: []pipelineHeading{
				{title: "Same", level: 1, start: 1},
				{title: "Deep", level: 3, start: 2},
				{title: "Same", level: 2, start: 3},
				{title: "Same", level: 2, start: 4},
				{title: "Deep", level: 6, start: 5},
				{title: "Same", level: 1, start: 6},
			},
		},
	}

	const generatedCount = 64
	docs := make([]pipelineDocument, 0, len(fixed)+generatedCount)
	docs = append(docs, fixed[:]...)
	rng := rand.New(rand.NewPCG(10, 42)) //nolint:gosec // The corpus must be reproducible.
	titles := []string{"Start", "Next step", "Café", "End"}
	for i := range generatedCount {
		doc := pipelineDocument{name: fmt.Sprintf("generated %02d", i+1)}
		var lines []string
		if rng.IntN(2) == 0 {
			lines = append(lines, "---", "title: Generated", "---")
		}
		for range 1 + rng.IntN(12) {
			level := 1 + rng.IntN(6)
			title := titles[rng.IntN(len(titles))]
			lines = append(lines, strings.Repeat("#", level)+" "+title)
			doc.headings = append(doc.headings, pipelineHeading{title: title, level: level, start: len(lines)})
			for range rng.IntN(4) {
				body := ""
				if rng.IntN(2) == 0 {
					body = "Body text."
				}
				lines = append(lines, body)
			}
		}
		doc.input = strings.Join(lines, "\n")
		if rng.IntN(2) == 0 {
			doc.input += "\n"
		} else {
			doc.input = strings.TrimRight(doc.input, "\n")
		}
		docs = append(docs, doc)
	}
	return docs
}

type pipelineRow struct {
	title      string
	start, end int
}

var asciiHeadingRow = regexp.MustCompile("^(?:\\|   |    )*(?:\\|-- |`-- )(\\S(?:.*\\S)?) +([0-9]+)-([0-9]+)$")

func readPipelineRows(t *testing.T, got cliResult) []pipelineRow {
	t.Helper()
	assertSuccess(t, got, got.stdout)
	lines := strings.Split(got.stdout, "\n")
	if len(lines) < 2 || lines[0] != "<stdin>" || lines[len(lines)-1] != "" {
		t.Fatalf("output = %q, want a <stdin> root and a final newline", got.stdout)
	}

	headingLines := lines[1 : len(lines)-1]
	rows := make([]pipelineRow, 0, len(headingLines))
	for _, line := range headingLines {
		match := asciiHeadingRow.FindStringSubmatch(line)
		if match == nil {
			t.Fatalf("malformed heading row %q", line)
		}
		start, startErr := strconv.Atoi(match[2])
		end, endErr := strconv.Atoi(match[3])
		if startErr != nil || endErr != nil || start < 1 || end < start {
			t.Fatalf("invalid line range in heading row %q", line)
		}
		rows = append(rows, pipelineRow{title: match[1], start: start, end: end})
	}
	return rows
}
