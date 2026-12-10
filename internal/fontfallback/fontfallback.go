// Package fontfallback picks, for each character of a text, the font that
// draws it: the requested (primary) font when it has a glyph for the
// character, otherwise the first fallback font that does. Layout (text
// measurement and line breaking) and the renderers share it so that text
// is measured with the same fonts it is drawn with.
package fontfallback

import (
	"strings"
	"unicode"

	"github.com/gpdf-dev/gpdf/pdf/font"
)

// glyphIDer is implemented by fonts that map characters to glyph IDs
// (TrueType fonts). Glyph ID 0 is the missing-glyph (.notdef) glyph.
type glyphIDer interface {
	GlyphID(r rune) uint16
}

// Covers reports whether f has a glyph for r. For TrueType fonts this is a
// glyph other than .notdef: their GlyphWidth also reports the .notdef
// width for characters they lack.
func Covers(f font.Font, r rune) bool {
	if g, ok := f.(glyphIDer); ok {
		return g.GlyphID(r) != 0
	}
	_, ok := f.GlyphWidth(r)
	return ok
}

// variantSuffixes are the suffixes gpdf appends to a family name for its
// bold and italic faces, longest first.
var variantSuffixes = []string{"-BoldItalic", "-Bold", "-Italic"}

// Suffix returns the variant suffix of a resolved font key ("-Bold",
// "-Italic", "-BoldItalic"), or "" for a regular face.
func Suffix(key string) string {
	for _, s := range variantSuffixes {
		if len(key) > len(s) && strings.HasSuffix(key, s) {
			return s
		}
	}
	return ""
}

// Keys returns the registration keys of the fallback fonts for a primary
// font key, in order. Each fallback family is used in the same variant as
// the primary (e.g. "Family-Bold") when that variant is registered, and as
// its base family otherwise. Families that are not registered (has returns
// false) and the primary itself are skipped.
func Keys(primary string, families []string, has func(key string) bool) []string {
	suffix := Suffix(primary)
	seen := map[string]bool{primary: true}
	var keys []string
	for _, family := range families {
		key := family + suffix
		if suffix == "" || !has(key) {
			key = family
		}
		if seen[key] || !has(key) {
			continue
		}
		seen[key] = true
		keys = append(keys, key)
	}
	return keys
}

// Run is a piece of text drawn with a single font.
type Run struct {
	// Font is the index of the font in the chain: 0 is the primary font,
	// 1 and up are the fallbacks in order.
	Font int
	Text string
}

// Split splits text into runs, each drawn with one font of the chain, as
// chosen by [Pick]. covers reports whether font i of the n fonts in the
// chain has a glyph for r.
func Split(text string, n int, covers func(i int, r rune) bool) []Run {
	var runs []Run
	start, current := 0, -1
	for i, r := range text {
		f := Pick(r, current, n, covers)
		if f != current {
			if current >= 0 {
				runs = append(runs, Run{Font: current, Text: text[start:i]})
			}
			start, current = i, f
		}
	}
	if current >= 0 {
		runs = append(runs, Run{Font: current, Text: text[start:]})
	}
	return runs
}

// Pick returns the font that draws r, given the font prev that drew the
// character before it (-1 at the start of the text):
//
//   - A character that belongs with the one before it (a combining mark,
//     ZWJ/ZWNJ, a variation selector or an emoji modifier) and a space
//     keep prev when prev has them, so that a cluster is never split
//     across fonts and spaces do not start runs of their own.
//   - Otherwise the first font of the chain that has r.
//   - A character no font has stays with the primary font (0), which draws
//     it as it does without fallback.
func Pick(r rune, prev, n int, covers func(i int, r rune) bool) int {
	if prev >= 0 && keepsFont(r) && covers(prev, r) {
		return prev
	}
	for i := 0; i < n; i++ {
		if covers(i, r) {
			return i
		}
	}
	return 0
}

// keepsFont reports whether r stays in the font of the character before
// it when that font has r.
func keepsFont(r rune) bool {
	switch {
	case r == ' ' || r == '\u00A0' || r == '\u3000':
		return true
	case r == '\u200C' || r == '\u200D': // ZWNJ, ZWJ
		return true
	case r >= 0xFE00 && r <= 0xFE0F, r >= 0xE0100 && r <= 0xE01EF: // variation selectors
		return true
	case r >= 0x1F3FB && r <= 0x1F3FF: // emoji skin tone modifiers
		return true
	}
	return unicode.In(r, unicode.Mn, unicode.Mc, unicode.Me)
}
