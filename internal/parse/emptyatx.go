package parse

import "bytes"

// prepareEmptyATX gives empty ATX candidates source positions without changing
// line numbering. The returned set contains their 1-based body line numbers.
func prepareEmptyATX(body []byte) ([]byte, map[int]struct{}) {
	var prepared []byte
	var emptyLines map[int]struct{}
	lineNumber, lineStart, copied := 1, 0, 0
	for line := range bytes.SplitSeq(body, []byte{'\n'}) {
		lineEnd := lineStart + len(line)
		if isEmptyATX(line) {
			if emptyLines == nil {
				emptyLines = make(map[int]struct{})
				prepared = make([]byte, 0, len(body)+len(" x"))
			}
			emptyLines[lineNumber] = struct{}{}
			prepared = append(prepared, body[copied:lineEnd]...)
			prepared = append(prepared, " x"...)
			copied = lineEnd
		}
		lineStart = lineEnd + 1
		lineNumber++
	}
	if emptyLines == nil {
		return body, nil
	}
	return append(prepared, body[copied:]...), emptyLines
}

func isEmptyATX(line []byte) bool {
	opening := bytes.TrimLeft(line, " ")
	if len(line)-len(opening) > 3 {
		return false
	}
	rest := bytes.TrimLeft(opening, "#")
	level := len(opening) - len(rest)
	if level < 1 || level > 6 {
		return false
	}
	if len(rest) == 0 {
		return true
	}
	if rest[0] != ' ' && rest[0] != '\t' {
		return false
	}
	rest = bytes.TrimLeft(rest, " \t")
	rest = bytes.TrimLeft(rest, "#")
	return len(bytes.TrimRight(rest, " \t")) == 0
}
