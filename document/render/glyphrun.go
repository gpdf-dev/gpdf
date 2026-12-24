package render

import (
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/gpdf-dev/gpdf/internal/fontglyph"
)

// Drawing text by glyph ID, for text shaped by a font.Shaper (see
// shaped.go): the shaper turns text into glyphs in visual order, and the
// renderer draws those glyphs as they are instead of mapping each rune to
// one glyph.

// glyphSpacing is the extra space, in points, added after glyphs drawn by
// ID: letter after each cluster and word after each space. Tc and Tw are
// not used for them: Tc would also space the marks of a cluster, and Tw
// does not apply to two-byte codes.
type glyphSpacing struct {
	letter, word float64
}

// writeGlyphs writes glyphs of one font as TJ arrays. In TJ, a number n
// moves the pen left by n/1000 em, so after a glyph whose PDF width is w
// (as written to /W) the adjustment w - advance makes the pen move by
// exactly the shaper's advance. Offset glyphs (marks) are written on their
// own, shifted with a leading adjustment and Ts.
//
// A glyph with text starts a cluster, which ends before the next glyph
// with text; sp adds space after each cluster and after spaces.
//
// f is the *font.TrueTypeFont the glyphs belong to.
func writeGlyphs(buf *strings.Builder, f any, unitsPerEm int, glyphs []fontglyph.Glyph, fontSize float64, sp glyphSpacing) {
	if unitsPerEm <= 0 {
		return
	}
	upem := float64(unitsPerEm)
	scale := 1000 / upem
	open := false
	for i, g := range glyphs {
		adv, _ := fontglyph.Advance(f, g.ID)
		pdfW := float64(adv * 1000 / unitsPerEm) // integer division, as in /W
		code := hex.EncodeToString(fontglyph.Encode(f, g.ID, g.Text))
		xAdv := float64(g.XAdvance)*scale + sp.after(glyphs, i)*1000/fontSize

		if g.XOffset == 0 && g.YOffset == 0 {
			if !open {
				buf.WriteByte('[')
				open = true
			}
			fmt.Fprintf(buf, "<%s>", code)
			if d := pdfW - xAdv; math.Abs(d) >= 0.0005 {
				fmt.Fprintf(buf, " %s ", fmtTJ(d))
			}
			continue
		}

		if open {
			buf.WriteString("] TJ\n")
			open = false
		}
		xOff := float64(g.XOffset) * scale
		if g.YOffset != 0 {
			fmt.Fprintf(buf, "%g Ts\n", float64(g.YOffset)*fontSize/upem)
		}
		fmt.Fprintf(buf, "[%s <%s> %s] TJ\n", fmtTJ(-xOff), code, fmtTJ(pdfW-xAdv+xOff))
		if g.YOffset != 0 {
			buf.WriteString("0 Ts\n")
		}
	}
	if open {
		buf.WriteString("] TJ\n")
	}
}

// after returns the extra space after glyphs[i], in points.
func (sp glyphSpacing) after(glyphs []fontglyph.Glyph, i int) float64 {
	var extra float64
	if sp.letter != 0 && (i == len(glyphs)-1 || glyphs[i+1].Text != "") {
		extra += sp.letter
	}
	if sp.word != 0 && glyphs[i].Text == " " {
		extra += sp.word
	}
	return extra
}

// fmtTJ formats a TJ adjustment (thousandths of an em) to three decimals.
func fmtTJ(v float64) string {
	return strconv.FormatFloat(math.Round(v*1000)/1000, 'f', -1, 64)
}

// utf16BEHex encodes s as a PDF text string: UTF-16BE with a byte order
// mark, in hex.
func utf16BEHex(s string) string {
	units := utf16.Encode([]rune(s))
	b := make([]byte, 2, 2+2*len(units))
	b[0], b[1] = 0xFE, 0xFF
	for _, u := range units {
		b = append(b, byte(u>>8), byte(u))
	}
	return strings.ToUpper(hex.EncodeToString(b))
}

// toUnicodeText merges the two glyph-to-text sources of a font. A glyph
// drawn from a rune maps to that rune (the lowest one if several runes
// share the glyph); otherwise it maps to the text the shaper gave it.
func toUnicodeText(runeToGID map[rune]uint16, usedGlyphs map[uint16]string) map[uint16]string {
	text := make(map[uint16]string, len(runeToGID)+len(usedGlyphs))
	for gid, s := range usedGlyphs {
		text[gid] = s
	}
	lowest := make(map[uint16]rune, len(runeToGID))
	for r, gid := range runeToGID {
		if prev, ok := lowest[gid]; !ok || r < prev {
			lowest[gid] = r
		}
	}
	for gid, r := range lowest {
		text[gid] = string(r)
	}
	return text
}
