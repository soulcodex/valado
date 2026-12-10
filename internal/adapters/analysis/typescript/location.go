package typescript

import (
	"fmt"
	"unicode/utf16"
	"unicode/utf8"
)

// advanceLocation follows the pinned producer: line breaks are LF bytes and a
// column counts UTF-16 code units from the byte after the last LF.
func advanceLocation(
	data []byte,
	from, to int,
	line, lineStart, units int,
) (int, int, int, error) {
	index := from
	for index < to {
		value, size := utf8.DecodeRune(data[index:])
		if value == utf8.RuneError && size == 1 {
			return 0, 0, 0, fmt.Errorf("source is not valid UTF-8")
		}
		if index+size > to {
			return 0, 0, 0, fmt.Errorf("span is not on a character boundary")
		}
		if value == '\n' {
			units++
			line++
			lineStart = units
		} else {
			units += utf16.RuneLen(value)
		}
		index += size
	}
	return line, lineStart, units, nil
}
