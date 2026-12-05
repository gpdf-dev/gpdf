package render

import (
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/internal/fontglyph"
)

// Drawing text by glyph ID. This is the renderer half of the groundwork
// for complex-script shaping (issue #55): a shaper turns text into glyphs
// in visual order, and the renderer draws those glyphs as they are instead
// of mapping each rune to one glyph. Nothing calls it from the public API
// yet.

// glyphRun is a sequence of glyphs from one registered TrueType font, in
// visual order.
type glyphRun struct {
	family string // key in PDFRenderer.ttFonts
	glyphs []fontglyph.Glyph
}

// renderGlyphRuns draws one line of shaped text at PDF coordinates (x, y).
// text is the logical text of the line. Glyphs are written by glyph ID
// with TJ, using its adjustments to apply the shaper's advances and text
// rise (Ts) for vertical offsets. The line is wrapped in an /ActualText
// span so that copying or searching returns the logical text rather than
// the glyphs in visual order.
//
// Letter and word spacing are applied as on the rune path for now. Whether
// letter spacing should apply to shaped text (it breaks joining scripts) is
// left to the public shaping API.
func (r *PDFRenderer) renderGlyphRuns(text string, runs []glyphRun, x, y, fontSize float64, style document.Style, simulateBold, simulateItalic bool) error {
	var buf strings.Builder
	fmt.Fprintf(&buf, "/Span <</ActualText <%s>>> BDC\n", utf16BEHex(text))
	buf.WriteString(style.Color.FillColorCmd())
	buf.WriteByte('\n')
	r.writeTextBoldSetup(&buf, simulateBold, style, fontSize)

	buf.WriteString("BT\n")
	if simulateBold {
		buf.WriteString("2 Tr\n")
	}
	if simulateItalic {
		fmt.Fprintf(&buf, "1 0 0.2126 1 %g %g Tm\n", x, y)
	} else {
		fmt.Fprintf(&buf, "%g %g Td\n", x, y)
	}
	r.writeTextSpacing(&buf, style)

	current := ""
	for _, run := range runs {
		ttf, ok := r.ttFonts[run.family]
		if !ok || len(run.glyphs) == 0 {
			continue
		}
		if run.family != current {
			resName, err := r.ensureFont(run.family)
			if err != nil {
				return err
			}
			fmt.Fprintf(&buf, "/%s %g Tf\n", resName, fontSize)
			current = run.family
		}
		writeGlyphs(&buf, ttf, ttf.Metrics().UnitsPerEm, run.glyphs, fontSize)
	}

	r.writeTextEnd(&buf, style, simulateBold)
	buf.WriteString("EMC\n")
	r.pageContent = append(r.pageContent, buf.String()...)
	return nil
}

// writeGlyphs writes glyphs of one font as TJ arrays. In TJ, a number n
// moves the pen left by n/1000 em, so after a glyph whose PDF width is w
// (as written to /W) the adjustment w - advance makes the pen move by
// exactly the shaper's advance. Offset glyphs (marks) are written on their
// own, shifted with a leading adjustment and Ts.
//
// f is the *font.TrueTypeFont the glyphs belong to.
func writeGlyphs(buf *strings.Builder, f any, unitsPerEm int, glyphs []fontglyph.Glyph, fontSize float64) {
	if unitsPerEm <= 0 {
		return
	}
	upem := float64(unitsPerEm)
	scale := 1000 / upem
	open := false
	for _, g := range glyphs {
		adv, _ := fontglyph.Advance(f, g.ID)
		pdfW := float64(adv * 1000 / unitsPerEm) // integer division, as in /W
		code := hex.EncodeToString(fontglyph.Encode(f, g.ID, g.Text))
		xAdv := float64(g.XAdvance) * scale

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
