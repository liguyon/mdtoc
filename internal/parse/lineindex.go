package parse

import "slices"

// lineIndex stores the byte offset of each line start in the body.
type lineIndex []int

func indexLines(body []byte) lineIndex {
	starts := lineIndex{0}
	for offset, b := range body {
		if b == '\n' {
			starts = append(starts, offset+1)
		}
	}
	return starts
}

// lineOf returns the 1-based body line containing offset.
func (starts lineIndex) lineOf(offset int) int {
	index, found := slices.BinarySearch(starts, offset)
	if found {
		return index + 1
	}
	return index
}
