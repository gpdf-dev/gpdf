package layout

import (
	"strings"
	"unicode/utf8"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/internal/textshape"
)

// Bidirectional text. When the font resolver has a text shaper (see
// template.WithShaper), each paragraph is given embedding levels by the
// shaper, lines are placed as textshape.Span nodes that carry the
// paragraph, and the runs of RichText lines are placed in visual order.

// textBidi holds the embedding levels of a Text node's content. The text
// is split into paragraphs at newlines, each resolved on its own.
type textBidi struct {
	runes  []rune
	levels []uint8
	paras  []bidiPara
}

// bidiPara is one paragraph of a textBidi: runes[start:end] at level.
type bidiPara struct {
	start, end int
	level      uint8
}

// newTextBidi resolves the levels of text with the shaper of the
// constraints' font resolver. It returns nil when there is no shaper or
// the shaper returns levels that do not match the text.
func newTextBidi(text string, dir document.TextDirection, constraints Constraints) *textBidi {
	s := textshape.Of(constraints.FontResolver)
	if s == nil {
		return nil
	}
	b := &textBidi{runes: []rune(text)}
	b.levels = make([]uint8, len(b.runes))
	start := 0
	for i := 0; i <= len(b.runes); i++ {
		if i < len(b.runes) && b.runes[i] != '\n' {
			continue
		}
		p := bidiPara{start: start, end: i}
		if i > start {
			levels, level := s.BidiLevels(b.runes[start:i], dir)
			if len(levels) != i-start {
				return nil
			}
			copy(b.levels[start:i], levels)
			p.level = level
		} else if dir == document.DirectionRTL {
			p.level = 1
		}
		if i < len(b.runes) {
			b.levels[i] = p.level
		}
		b.paras = append(b.paras, p)
		start = i + 1
	}
	return b
}

// direction returns the resolved direction of a text whose levels are b:
// that of its only paragraph, or dir when it has several, which may
// differ.
func (b *textBidi) direction(dir document.TextDirection) document.TextDirection {
	if len(b.paras) == 1 {
		return textshape.Direction(b.paras[0].level)
	}
	return dir
}

// span wraps a placed line, the runes [start, end) of the text, as a
// textshape.Span of its paragraph. The line's direction is set to the
// paragraph's.
func (b *textBidi) span(line *document.Text, start, end int) document.DocumentNode {
	for _, p := range b.paras {
		if start < p.start || end > p.end {
			continue
		}
		t := *line
		t.TextStyle.Direction = textshape.Direction(p.level)
		return &textshape.Span{
			Text:      t,
			Para:      b.runes[p.start:p.end],
			Levels:    b.levels[p.start:p.end],
			ParaLevel: p.level,
			Start:     start - p.start,
			End:       end - p.start,
		}
	}
	return line
}

// lineRuneRanges returns the rune range of each line in text, where lines
// are the output of breaking text (see remainingText). It returns nil when
// the lines cannot be matched to the text.
func lineRuneRanges(text string, lines []string) [][2]int {
	ranges := make([][2]int, len(lines))
	cursor, runeCursor := 0, 0
	for j, line := range lines {
		start, ok := matchLine(text, line, cursor, j > 0)
		if !ok {
			return nil
		}
		runeStart := runeCursor + utf8.RuneCountInString(text[cursor:start])
		runeEnd := runeStart + utf8.RuneCountInString(line)
		ranges[j] = [2]int{runeStart, runeEnd}
		cursor, runeCursor = start+len(line), runeEnd
	}
	return ranges
}

// spacedChars returns the number of characters of text that letter
// spacing applies to. Through a shaper, characters of joining scripts are
// not letter-spaced.
func spacedChars(text string, shaped bool) int {
	if !shaped {
		return utf8.RuneCountInString(text)
	}
	n := 0
	for _, r := range text {
		if !textshape.IsJoining(r) {
			n++
		}
	}
	return n
}

// richBidi holds the embedding levels of a RichText paragraph: the
// non-empty fragments joined.
type richBidi struct {
	para   []rune
	levels []uint8
	level  uint8
}

// newRichBidi resolves the levels of a RichText paragraph with the shaper
// of the constraints' font resolver, or returns nil (see newTextBidi).
func newRichBidi(fragments []document.RichTextFragment, dir document.TextDirection, constraints Constraints) *richBidi {
	s := textshape.Of(constraints.FontResolver)
	if s == nil {
		return nil
	}
	var sb strings.Builder
	for _, f := range fragments {
		sb.WriteString(f.Content)
	}
	b := &richBidi{para: []rune(sb.String())}
	if len(b.para) == 0 {
		return nil
	}
	b.levels, b.level = s.BidiLevels(b.para, dir)
	if len(b.levels) != len(b.para) {
		return nil
	}
	return b
}

// splitByLevel splits a word starting at rune offset start of the
// paragraph into parts of a single level.
func (b *richBidi) splitByLevel(word string, start int) []textRun {
	runes := []rune(word)
	var parts []textRun
	from := 0
	for i := 1; i <= len(runes); i++ {
		if i < len(runes) && b.levels[start+i] == b.levels[start+from] {
			continue
		}
		parts = append(parts, textRun{
			text:     string(runes[from:i]),
			start:    start + from,
			end:      start + i,
			level:    b.levels[start+from],
			attached: from > 0,
		})
		from = i
	}
	return parts
}

// visualOrder returns the indices of a line's runs in visual order.
func (b *richBidi) visualOrder(runs []textRun) []int {
	levels := make([]uint8, len(runs))
	for i, r := range runs {
		levels[i] = r.level
	}
	// Rule L1: whitespace at the end of the line takes the paragraph
	// level. Trailing space runs are trimmed by fillLines, so this only
	// matters for a line of spaces.
	for i := len(runs) - 1; i >= 0 && runs[i].isSpace; i-- {
		levels[i] = b.level
	}
	return textshape.Reorder(levels)
}

// span returns the placed node of a run of a RichText line.
func (b *richBidi) span(run textRun) document.DocumentNode {
	style := run.style
	style.Direction = textshape.Direction(run.level)
	return &textshape.Span{
		Text:      document.Text{Content: run.text, TextStyle: style},
		Para:      b.para,
		Levels:    b.levels,
		ParaLevel: b.level,
		Start:     run.start,
		End:       run.end,
	}
}
