// Package textshape holds the parts of complex-script text layout that are
// shared by layout, rendering and the template font resolver when a
// [font.Shaper] is configured: splitting text into runs by font and
// embedding level, shaping them, and reordering them for display
// (Unicode Bidi rule L2).
package textshape

import (
	"fmt"
	"unicode"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/internal/fontfallback"
	"github.com/gpdf-dev/gpdf/internal/fontglyph"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

// Provider is implemented by font resolvers that lay out text with a
// shaper, so that layout and overlay rendering use the same one.
type Provider interface {
	TextShaper() font.Shaper
}

// Of returns the shaper of v when v is a [Provider], or nil.
func Of(v any) font.Shaper {
	if p, ok := v.(Provider); ok {
		return p.TextShaper()
	}
	return nil
}

// Span is a piece of a paragraph placed by layout when a shaper is
// configured: a wrapped line of a Text node, or a run of a RichText line.
// It carries the paragraph so that the renderer shapes the span with its
// surrounding text as context and reorders it with the levels resolved
// for the whole paragraph.
type Span struct {
	document.Text
	// Para is the paragraph in logical order.
	Para []rune
	// Levels are the embedding levels of Para, one per rune.
	Levels []uint8
	// ParaLevel is the paragraph embedding level.
	ParaLevel uint8
	// Start and End delimit the span in Para.
	Start, End int
}

// Direction returns the text direction of an embedding level.
func Direction(level uint8) font.Direction {
	if level%2 == 1 {
		return font.DirectionRTL
	}
	return font.DirectionLTR
}

// Reorder returns the indices of items in visual order, left to right,
// given the embedding level of each item in logical order (rule L2):
// from the highest level down to the lowest odd level, every maximal
// sequence of items at that level or higher is reversed.
func Reorder(levels []uint8) []int {
	order := make([]int, len(levels))
	for i := range order {
		order[i] = i
	}
	var maxLevel uint8
	minOdd := uint8(255)
	for _, l := range levels {
		if l > maxLevel {
			maxLevel = l
		}
		if l%2 == 1 && l < minOdd {
			minOdd = l
		}
	}
	if minOdd == 255 {
		return order
	}
	for level := maxLevel; level >= minOdd; level-- {
		for i := 0; i < len(order); {
			if levels[order[i]] < level {
				i++
				continue
			}
			j := i
			for j < len(order) && levels[order[j]] >= level {
				j++
			}
			for a, b := i, j-1; a < b; a, b = a+1, b-1 {
				order[a], order[b] = order[b], order[a]
			}
			i = j
		}
	}
	return order
}

// LineLevels returns the levels of para[start:end] as one line: the
// paragraph levels with whitespace at the end of the line reset to the
// paragraph level (rule L1).
func LineLevels(para []rune, levels []uint8, start, end int, paraLevel uint8) []uint8 {
	out := make([]uint8, end-start)
	copy(out, levels[start:end])
	for i := end - 1; i >= start && unicode.IsSpace(para[i]); i-- {
		out[i-start] = paraLevel
	}
	return out
}

// joiningScripts are the scripts whose letters join (Unicode
// ArabicShaping.txt). Letter spacing is not applied to them, since space
// between their glyphs breaks the joins.
var joiningScripts = []*unicode.RangeTable{
	unicode.Arabic, unicode.Syriac, unicode.Nko, unicode.Mandaic, unicode.Mongolian,
	unicode.Adlam, unicode.Hanifi_Rohingya,
	unicode.Phags_Pa, unicode.Manichaean, unicode.Psalter_Pahlavi,
	unicode.Sogdian, unicode.Old_Uyghur, unicode.Chorasmian,
}

// IsJoining reports whether r belongs to a script whose letters join.
func IsJoining(r rune) bool {
	return r >= 0x0600 && unicode.IsOneOf(joiningScripts, r)
}

// HasJoining reports whether any rune of rs belongs to a joining script.
func HasJoining(rs []rune) bool {
	for _, r := range rs {
		if IsJoining(r) {
			return true
		}
	}
	return false
}

// Face is one font of a fallback chain.
type Face struct {
	// Key is the font's registration key, or the name of a standard font.
	Key string
	// Font measures text and reports coverage.
	Font font.Font
	// TT is the TrueType font, nil for a standard font. Only TrueType
	// faces are shaped; text in a standard font is drawn as it is.
	TT *font.TrueTypeFont
}

// Piece is a run of a paragraph drawn with one face at one level.
type Piece struct {
	// Face is the index of the face in the chain.
	Face int
	// Start and End delimit the piece in the paragraph.
	Start, End int
	// Level is the embedding level of the piece.
	Level uint8
	// Glyphs are the shaped glyphs in visual order, nil when the face is
	// not shaped.
	Glyphs []font.Glyph
}

// Split splits para[start:end] into pieces, in logical order, at changes
// of face (chosen per character as for font fallback, see
// [fontfallback.Pick]) and of level. levels are the levels of
// para[start:end] (see [LineLevels]).
func Split(para []rune, levels []uint8, start, end int, faces []Face) []Piece {
	var pieces []Piece
	prev := -1
	for i := start; i < end; i++ {
		face := 0
		if len(faces) > 1 {
			face = fontfallback.Pick(para[i], prev, len(faces), func(f int, r rune) bool {
				return fontfallback.Covers(faces[f].Font, r)
			})
		}
		prev = face
		level := levels[i-start]
		if n := len(pieces); n > 0 && pieces[n-1].Face == face && pieces[n-1].Level == level {
			pieces[n-1].End = i + 1
			continue
		}
		pieces = append(pieces, Piece{Face: face, Start: i, End: i + 1, Level: level})
	}
	return pieces
}

// Shape shapes the pieces drawn with a TrueType face. An error from the
// shaper is returned with the face key.
func Shape(s font.Shaper, para []rune, pieces []Piece, faces []Face) error {
	for i := range pieces {
		p := &pieces[i]
		face := faces[p.Face]
		if face.TT == nil {
			continue
		}
		glyphs, err := s.Shape(font.ShapeRun{
			Paragraph: para,
			Start:     p.Start,
			End:       p.End,
			Face:      font.ShapeFace{Key: face.Key, Data: fontglyph.Data(face.TT)},
			Direction: Direction(p.Level),
		})
		if err != nil {
			return fmt.Errorf("shaping text with font %q: %w", face.Key, err)
		}
		if glyphs == nil {
			glyphs = []font.Glyph{}
		}
		p.Glyphs = glyphs
	}
	return nil
}

// Advances returns the advance of each rune of para[start:end] in ems,
// for the pieces covering that range. A shaped glyph's advance counts for
// the first rune of its cluster; an unshaped rune is measured as
// [font.MeasureString] measures it.
func Advances(para []rune, start, end int, pieces []Piece, faces []Face) []float64 {
	adv := make([]float64, end-start)
	for _, p := range pieces {
		f := faces[p.Face].Font
		upem := float64(f.Metrics().UnitsPerEm)
		if upem == 0 {
			continue
		}
		if p.Glyphs == nil {
			for i := p.Start; i < p.End; i++ {
				adv[i-start] = float64(runeWidth(f, para[i])) / upem
			}
			continue
		}
		for _, g := range p.Glyphs {
			c := g.Cluster
			if c < p.Start || c >= p.End {
				c = p.Start
			}
			adv[c-start] += float64(g.XAdvance) / upem
		}
	}
	return adv
}

// Width returns the advance of a piece in ems.
func Width(para []rune, p Piece, faces []Face) float64 {
	var w float64
	for _, a := range Advances(para, p.Start, p.End, []Piece{p}, faces) {
		w += a
	}
	return w
}

// runeWidth returns the advance of r in f in design units: a character f
// lacks takes the width of a space, as in [font.MeasureString].
func runeWidth(f font.Font, r rune) int {
	w, ok := f.GlyphWidth(r)
	if !ok {
		w, _ = f.GlyphWidth(' ')
	}
	return w
}

// GlyphTexts returns the text each glyph of a shaped piece stands for, for
// ToUnicode: the first glyph of a cluster (in the order returned) gets the
// characters of the cluster, from its first rune up to the next cluster,
// and the other glyphs of the cluster get none.
func GlyphTexts(para []rune, p Piece) []string {
	starts := make(map[int]bool, len(p.Glyphs))
	for _, g := range p.Glyphs {
		if g.Cluster >= p.Start && g.Cluster < p.End {
			starts[g.Cluster] = true
		}
	}
	texts := make([]string, len(p.Glyphs))
	done := make(map[int]bool, len(starts))
	for i, g := range p.Glyphs {
		c := g.Cluster
		if !starts[c] || done[c] {
			continue
		}
		done[c] = true
		e := c + 1
		for e < p.End && !starts[e] {
			e++
		}
		texts[i] = string(para[c:e])
	}
	return texts
}
