// Package fontfallback picks, for each character of a text, the font that
// draws it: the requested (primary) font when it has a glyph for the
// character, otherwise the first fallback font that does. Layout (text
// measurement and line breaking) and the renderers share it so that text
// is measured with the same fonts it is drawn with.
package fontfallback

import (
	"strings"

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

// Split splits text into runs, each drawn with the first font of the chain
// that covers its characters. covers reports whether font i of the n fonts
// in the chain has a glyph for r. Characters no font covers stay with the
// primary font, which draws them as it does without fallback.
func Split(text string, n int, covers func(i int, r rune) bool) []Run {
	var runs []Run
	start, current := 0, -1
	for i, r := range text {
		f := pick(r, n, covers)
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

func pick(r rune, n int, covers func(i int, r rune) bool) int {
	for i := 0; i < n; i++ {
		if covers(i, r) {
			return i
		}
	}
	return 0
}
