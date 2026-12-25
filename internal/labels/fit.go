package labels

import (
	"strings"
	"unicode"
)

// Font sizes are in points.
const (
	maxFontSize  = 12.0
	MinFontSize  = 5.0
	fontSizeStep = 0.25
	lineSpacing  = 1.15 // line height relative to the font size
)

// fit returns the largest font size at which the text fits into w x h points,
// and its lines. Words are broken only if the text does not fit otherwise even
// at the smallest size.
func fit(chars []char, fonts fontSet, w, h float64) (size float64, lines [][]char, ok bool) {
	for size = maxFontSize; size >= MinFontSize; size -= fontSizeStep {
		lines, broken := wrap(chars, fonts, w/size)
		if !broken && textHeight(len(lines), size) <= h {
			return size, lines, true
		}
	}
	size = MinFontSize
	lines, _ = wrap(chars, fonts, w/size)
	return size, lines, textHeight(len(lines), size) <= h
}

func textHeight(lines int, size float64) float64 {
	return float64(lines) * size * lineSpacing
}

// wrap breaks text at spaces and between Japanese characters. The width is
// relative to the font size. broken is true if a word had to be split.
func wrap(chars []char, fonts fontSet, width float64) (lines [][]char, broken bool) {
	var line []char
	lineW := 0.0
	breakAt := -1 // where in line a new line may start

	flush := func(next []char) {
		lines = append(lines, trimRight(line))
		line = append([]char(nil), next...)
		lineW, breakAt = 0, -1
		for _, c := range line {
			lineW += fonts.width(c)
		}
	}

	for _, c := range chars {
		if c.r == '\n' {
			flush(nil)
			continue
		}
		cw := fonts.width(c)
		if len(line) > 0 && canBreak(line[len(line)-1].r, c.r) {
			breakAt = len(line)
		}
		// A space may stick out at the end of a line: it will be trimmed.
		if c.r != ' ' && lineW+cw > width && len(line) > 0 {
			if breakAt >= 0 {
				rest := line[breakAt:]
				line = line[:breakAt]
				flush(rest)
			}
			if lineW+cw > width && len(line) > 0 {
				broken = true
				flush(nil)
			}
		}
		line = append(line, c)
		lineW += cw
	}
	flush(nil)

	// Empty lines at the edges would shift the vertical centring.
	for len(lines) > 0 && len(lines[0]) == 0 {
		lines = lines[1:]
	}
	for len(lines) > 0 && len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	return lines, broken
}

// canBreak reports whether a line may end with prev and the next start with next.
func canBreak(prev, next rune) bool {
	if prev == ' ' {
		return next != ' '
	}
	return isJapanese(prev) && isJapanese(next) &&
		!strings.ContainsRune("ー・、。，．」』）】〉》！？々ァィゥェォッャュョヮヵヶぁぃぅぇぉっゃゅょゎ", next) &&
		!strings.ContainsRune("「『（【〈《", prev)
}

func isJapanese(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) ||
		(r >= 0x3000 && r <= 0x30FF) || (r >= 0xFF00 && r <= 0xFFEF)
}

func trimRight(line []char) []char {
	for len(line) > 0 && line[len(line)-1].r == ' ' {
		line = line[:len(line)-1]
	}
	return line
}
