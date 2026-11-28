package source_test

import (
	"io"
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/liguyon/mdtoc/internal/source"
)

func TestRead(t *testing.T) {
	t.Parallel()

	const twoLFLines = "a\nb\n"
	tests := []struct {
		name         string
		input        string
		wantText     string
		wantWarnings []source.Warning
		wantLines    int
	}{
		{name: "empty"},
		{name: "BOM only", input: "\uFEFF"},
		{name: "leading BOM", input: "\uFEFF# Title\n", wantText: "# Title\n", wantLines: 1},
		{name: "interior BOM", input: "a\uFEFFb", wantText: "a\uFEFFb", wantLines: 1},
		{name: "valid multibyte text", input: "café �", wantText: "café �", wantLines: 1},
		{
			name: "invalid UTF-8 runs", input: "a\xff\xfeb\xff\r\nc", wantText: "a\uFFFDb\uFFFD\nc", wantLines: 2,
			wantWarnings: []source.Warning{{Code: "invalid_utf8_replaced", Message: "invalid UTF-8 replaced"}},
		},
		{name: "LF", input: twoLFLines, wantText: twoLFLines, wantLines: 2},
		{name: "CRLF", input: "a\r\nb\r\n", wantText: twoLFLines, wantLines: 2},
		{name: "lone CR", input: "a\rb\r", wantText: twoLFLines, wantLines: 2},
		{name: "mixed endings", input: "a\r\nb\rc\nd", wantText: "a\nb\nc\nd", wantLines: 4},
		{name: "single newline", input: "\n", wantText: "\n", wantLines: 1},
		{name: "unterminated final line", input: "a\nb", wantText: "a\nb", wantLines: 2},
		{name: "multiple trailing newlines", input: "a\n\n\n", wantText: "a\n\n\n", wantLines: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			const name = "./notes.md"
			doc, err := source.Read(name, strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("Read() error = %v", err)
			}
			if doc.Name != name {
				t.Errorf("Name = %q, want %q", doc.Name, name)
			}
			if string(doc.Text) != tt.wantText {
				t.Errorf("Text = %q, want %q", doc.Text, tt.wantText)
			}
			if doc.Lines != tt.wantLines {
				t.Errorf("Lines = %d, want %d", doc.Lines, tt.wantLines)
			}
			if !slices.Equal(doc.Warnings, tt.wantWarnings) {
				t.Errorf("Warnings = %+v, want %+v", doc.Warnings, tt.wantWarnings)
			}
		})
	}
}

func TestReadError(t *testing.T) {
	t.Parallel()

	readErr := &fs.PathError{Op: "read", Path: "notes.md", Err: io.ErrUnexpectedEOF}
	tests := []struct {
		reader io.Reader
		name   string
	}{
		{name: "immediate error", reader: iotest.ErrReader(readErr)},
		{name: "partial read", reader: io.MultiReader(strings.NewReader("# Partial\n"), iotest.ErrReader(readErr))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			doc, err := source.Read("notes.md", tt.reader)
			//nolint:errorlint // The original error must be returned unchanged.
			if err != readErr {
				t.Errorf("Read() error = %v, want original error %v", err, readErr)
			}
			if !reflect.DeepEqual(doc, source.Doc{}) {
				t.Errorf("Read() document = %#v, want zero-value Doc", doc)
			}
		})
	}
}
