package parse_test

import (
	"slices"
	"testing"

	"github.com/liguyon/mdtoc/internal/parse"
)

func TestHeadings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want []parse.Heading
	}{
		{
			name: "ATX and Setext headings in source order",
			body: "é preface\n\n  ## ATX ###\n\nFirst title\nSecond title\n===\n\nOther title\n---\n\n###### Final",
			want: []parse.Heading{
				{Level: 2, Text: "ATX", Start: 3},
				{Level: 1, Text: "First title Second title", Start: 5},
				{Level: 2, Text: "Other title", Start: 9},
				{Level: 6, Text: "Final", Start: 12},
			},
		},
		{
			name: "containers code and thematic breaks",
			body: "# Kept\n\n" +
				"> # Quote\n\n" +
				"- # List\n\n" +
				"<div>\n# HTML\n</div>\n\n" +
				"~~~\n# Fence\n~~~\n\n" +
				"    # Indented\n\n" +
				"---\n\n## Also kept\n",
			want: []parse.Heading{
				{Level: 1, Text: "Kept", Start: 1},
				{Level: 2, Text: "Also kept", Start: 19},
			},
		},
		{name: "empty body"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertHeadings(t, []byte(tt.body), 0, tt.want)
		})
	}
}

func TestHeadingsAfterFrontmatter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  []parse.Heading
	}{
		{
			name:  "heading after front matter and blank line",
			input: "---\n# Ignored\n...\n\n## Visible\n",
			want:  []parse.Heading{{Level: 2, Text: "Visible", Start: 5}},
		},
		{
			name:  "empty heading after front matter",
			input: "---\n# Ignored\n...\n\n##\n",
			want:  []parse.Heading{{Level: 2, Text: "(untitled)", Start: 5}},
		},
		{
			name:  "front matter only",
			input: "---\n# Ignored\n...\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			body, fmLines := parse.SplitFrontmatter([]byte(tt.input))
			assertHeadings(t, body, fmLines, tt.want)
		})
	}
}

func TestEmptyATXHeadings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want []parse.Heading
	}{
		{
			name: "consecutive empty headings with closing hashes and whitespace",
			body: "#\n## ##\n   ###  \n####\t\n",
			want: []parse.Heading{
				{Level: 1, Text: "(untitled)", Start: 1},
				{Level: 2, Text: "(untitled)", Start: 2},
				{Level: 3, Text: "(untitled)", Start: 3},
				{Level: 4, Text: "(untitled)", Start: 4},
			},
		},
		{
			name: "empty final heading without newline",
			body: "# Kept\n######",
			want: []parse.Heading{
				{Level: 1, Text: "Kept", Start: 1},
				{Level: 6, Text: "(untitled)", Start: 2},
			},
		},
		{
			name: "skip candidates inside a fence and a list",
			body: "~~~\n#\n~~~\n\n- Item\n  #\n\n## Visible\n",
			want: []parse.Heading{
				{Level: 2, Text: "Visible", Start: 8},
			},
		},
		{
			name: "keep a real x title and a later Setext heading",
			body: "#\n## x\n\nCafé\nSecond line\n===\n",
			want: []parse.Heading{
				{Level: 1, Text: "(untitled)", Start: 1},
				{Level: 2, Text: "x", Start: 2},
				{Level: 1, Text: "Café Second line", Start: 4},
			},
		},
		{
			// Architecture §8 (L1) documents the placeholder's effect on this link definition.
			name: "bare hash destination of a link definition",
			body: "[label]:\n#\n",
			want: []parse.Heading{
				{Level: 1, Text: "(untitled)", Start: 2},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertHeadings(t, []byte(tt.body), 0, tt.want)
		})
	}
}

func assertHeadings(t *testing.T, body []byte, fmLines int, want []parse.Heading) {
	t.Helper()

	got, err := parse.Headings(body, fmLines)
	if err != nil {
		t.Fatalf("Headings returned an error: %v", err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("Headings = %+v, want %+v", got, want)
	}
}
