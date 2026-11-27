package parse

import (
	"strings"
	"unicode"

	"github.com/yuin/goldmark/v2/ast"
)

const untitled = "(untitled)"

func headingTitle(heading *ast.Heading, src []byte) string {
	var text strings.Builder
	appendTitleChildren(&text, heading, src)
	title := strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, text.String()))
	if title == "" {
		return untitled
	}
	return title
}

func appendTitleChildren(text *strings.Builder, parent ast.Node, src []byte) {
	for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
		switch node := child.(type) {
		case *ast.Text:
			text.WriteString(node.Value.Value(src))
			if node.SoftLineBreak() || node.HardLineBreak() {
				text.WriteByte(' ')
			}
		case *ast.CodeSpan:
			text.WriteString(node.Value.Value(src))
		case *ast.AutoLink:
			text.WriteString(node.Label.Value(src))
		case *ast.RawHTML:
		default:
			appendTitleChildren(text, child, src)
		}
	}
}
