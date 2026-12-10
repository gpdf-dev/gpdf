// Package testshaper provides a fake font.Shaper for tests, so that text
// shaping can be tested without a shaping engine.
package testshaper

import (
	"errors"
	"sync"
	"unicode"

	"github.com/gpdf-dev/gpdf/pdf/font"
)

// Shaper is a fake [font.Shaper]. Its bidi levels follow a few simplified
// rules: Hebrew and Arabic letters are right-to-left, other letters
// left-to-right, digits take the direction of the paragraph or of the
// letters before them, and other characters take the direction of the
// letters around them when it is the same on both sides, else the
// paragraph's. It shapes one glyph per rune, except for ligatures, and
// returns right-to-left runs reversed.
type Shaper struct {
	// GIDs maps runes to glyph IDs; a missing rune gets glyph 0.
	GIDs map[rune]uint16
	// Advances maps glyph IDs to advances; a missing glyph advances 500.
	Advances map[uint16]int
	// Ligatures maps two-rune sequences to the glyph that replaces them.
	Ligatures map[string]uint16
	// Marks maps glyph IDs to an offset (x, y) applied to the glyph,
	// which then does not advance.
	Marks map[uint16][2]int
	// Fail makes Shape fail for the face with this key.
	Fail string

	mu   sync.Mutex
	runs []font.ShapeRun
}

// ErrShape is the error Shape returns for the face named by Fail.
var ErrShape = errors.New("testshaper: cannot shape")

// Runs returns the runs Shape was called with, in call order.
func (s *Shaper) Runs() []font.ShapeRun {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]font.ShapeRun(nil), s.runs...)
}

// Reset forgets the recorded runs.
func (s *Shaper) Reset() {
	s.mu.Lock()
	s.runs = nil
	s.mu.Unlock()
}

type class int

const (
	neutral class = iota
	ltr
	rtl
	number
)

func classOf(r rune) class {
	switch {
	case r >= 0x0590 && r <= 0x08FF:
		if unicode.IsDigit(r) {
			return number
		}
		return rtl
	case unicode.IsLetter(r):
		return ltr
	case unicode.IsDigit(r):
		return number
	}
	return neutral
}

// BidiLevels implements [font.Shaper].
func (s *Shaper) BidiLevels(paragraph []rune, dir font.Direction) ([]uint8, uint8) {
	classes := make([]class, len(paragraph))
	for i, r := range paragraph {
		classes[i] = classOf(r)
	}
	para := paragraphLevel(classes, dir)
	strong := strongClasses(classes, para)

	levels := make([]uint8, len(paragraph))
	for i, c := range strong {
		levels[i] = levelOf(c, classes[i] == number, para)
	}
	resolveNeutrals(levels, strong, para)
	return levels, para
}

// paragraphLevel returns the level of a paragraph: from dir, or from its
// first letter with DirectionAuto.
func paragraphLevel(classes []class, dir font.Direction) uint8 {
	switch dir {
	case font.DirectionRTL:
		return 1
	case font.DirectionLTR:
		return 0
	}
	for _, c := range classes {
		if c == rtl {
			return 1
		}
		if c == ltr {
			return 0
		}
	}
	return 0
}

// strongClasses returns the classes with digits after right-to-left
// letters turned right-to-left, and neutrals left neutral.
func strongClasses(classes []class, para uint8) []class {
	strong := make([]class, len(classes))
	prev := ltr
	if para == 1 {
		prev = rtl
	}
	for i, c := range classes {
		switch c {
		case ltr, rtl:
			prev = c
			strong[i] = c
		case number:
			strong[i] = number
			if prev == rtl {
				strong[i] = rtl
			}
		}
	}
	return strong
}

// resolveNeutrals gives each sequence of neutrals the level of the
// letters on both sides when they agree, else the paragraph level.
func resolveNeutrals(levels []uint8, strong []class, para uint8) {
	for i := 0; i < len(strong); {
		if strong[i] != neutral {
			i++
			continue
		}
		j := i
		for j < len(strong) && strong[j] == neutral {
			j++
		}
		level := para
		if before, after := side(strong, i-1, para), side(strong, j, para); before == after {
			level = levelOf(before, false, para)
		}
		for k := i; k < j; k++ {
			levels[k] = level
		}
		i = j
	}
}

// side returns the direction of strong[i] for resolving neutrals, the
// paragraph's at either end.
func side(strong []class, i int, para uint8) class {
	if i < 0 || i >= len(strong) {
		if para == 1 {
			return rtl
		}
		return ltr
	}
	if strong[i] == number {
		return ltr
	}
	return strong[i]
}

// levelOf returns the level of a character of class c in a paragraph at
// level para. Digits in a right-to-left context are one level up.
func levelOf(c class, digit bool, para uint8) uint8 {
	switch {
	case c == rtl && digit:
		return 2
	case c == rtl:
		return 1
	case c == ltr || c == number:
		if para == 1 {
			return 2
		}
		return 0
	}
	return para
}

// Shape implements [font.Shaper].
func (s *Shaper) Shape(run font.ShapeRun) ([]font.Glyph, error) {
	s.mu.Lock()
	s.runs = append(s.runs, run)
	s.mu.Unlock()
	if s.Fail != "" && run.Face.Key == s.Fail {
		return nil, ErrShape
	}

	var glyphs []font.Glyph
	p := run.Paragraph
	for i := run.Start; i < run.End; i++ {
		gid, n := s.GIDs[p[i]], 1
		if i+1 < run.End {
			if lig, ok := s.Ligatures[string(p[i:i+2])]; ok {
				gid, n = lig, 2
			}
		}
		g := font.Glyph{ID: gid, Cluster: i, XAdvance: 500}
		if adv, ok := s.Advances[gid]; ok {
			g.XAdvance = adv
		}
		if off, ok := s.Marks[gid]; ok {
			g.XOffset, g.YOffset, g.XAdvance = off[0], off[1], 0
		}
		glyphs = append(glyphs, g)
		i += n - 1
	}
	if run.Direction == font.DirectionRTL {
		for a, b := 0, len(glyphs)-1; a < b; a, b = a+1, b-1 {
			glyphs[a], glyphs[b] = glyphs[b], glyphs[a]
		}
	}
	return glyphs, nil
}
