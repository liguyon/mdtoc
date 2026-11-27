package parse_test

import (
	"testing"

	"github.com/liguyon/mdtoc/internal/parse"
)

func TestSplitFrontmatter(t *testing.T) {
	t.Parallel()

	const heading = "# Title\n"
	tests := []struct {
		name      string
		input     string
		wantBody  string
		wantLines int
	}{
		{
			name:      "dash closer",
			input:     "---\ntitle: Notes\n---\n" + heading,
			wantBody:  heading,
			wantLines: 3,
		},
		{
			name:      "dot closer",
			input:     "---\ntitle: Notes\n...\n" + heading,
			wantBody:  heading,
			wantLines: 3,
		},
		{
			name:      "opener with trailing spaces and tabs",
			input:     "--- \t \n---\n" + heading,
			wantBody:  heading,
			wantLines: 2,
		},
		{
			name:     "unterminated opener",
			input:    "---\ntitle: Notes\n" + heading,
			wantBody: "---\ntitle: Notes\n" + heading,
		},
		{
			name:     "opener below line one",
			input:    "\n---\ntitle: Notes\n---\n" + heading,
			wantBody: "\n---\ntitle: Notes\n---\n" + heading,
		},
		{
			name:     "indented opener",
			input:    " ---\ntitle: Notes\n...\n" + heading,
			wantBody: " ---\ntitle: Notes\n...\n" + heading,
		},
		{
			name:      "first exact closer preserves remaining lines",
			input:     "---\n--- \t\n...\n\n---\n" + heading,
			wantBody:  "\n---\n" + heading,
			wantLines: 3,
		},
		{
			name:      "front matter only with final newline",
			input:     "---\ntitle: Notes\n---\n",
			wantLines: 3,
		},
		{
			name:      "front matter only without final newline",
			input:     "---\ntitle: Notes\n...",
			wantLines: 3,
		},
		{name: "empty input"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			body, fmLines := parse.SplitFrontmatter([]byte(tt.input))
			if string(body) != tt.wantBody || fmLines != tt.wantLines {
				t.Errorf("SplitFrontmatter(%q) = (%q, %d), want (%q, %d)",
					tt.input, body, fmLines, tt.wantBody, tt.wantLines)
			}
		})
	}
}
