// Package parse handles Markdown front matter and blocks.
package parse

import "bytes"

// SplitFrontmatter returns the body of LF-normalized Markdown and the number
// of lines consumed by its front matter, including both delimiters.
func SplitFrontmatter(text []byte) (body []byte, fmLines int) {
	opener, rest, hasNewline := bytes.Cut(text, []byte("\n"))
	if !hasNewline || string(bytes.TrimRight(opener, " \t")) != "---" {
		return text, 0
	}

	for lineNumber := 2; len(rest) > 0; lineNumber++ {
		var line []byte
		line, rest, _ = bytes.Cut(rest, []byte("\n"))
		switch string(line) {
		case "---", "...":
			return rest, lineNumber
		}
	}

	return text, 0
}
