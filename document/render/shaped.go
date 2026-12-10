package render

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/internal/fontfallback"
	"github.com/gpdf-dev/gpdf/internal/fontglyph"
	"github.com/gpdf-dev/gpdf/internal/textshape"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

// Drawing text through a font.Shaper (see template.WithShaper). A line is
// split into pieces by font and embedding level; pieces in TrueType fonts
// are shaped, and the pieces are drawn in visual order (Unicode Bidi rule
// L2). Lines laid out with a shaper arrive as textshape.Span nodes that
// carry their paragraph, so that each piece is shaped with its context.

// shapeEnv holds what drawing through a shaper needs from a renderer.
type shapeEnv struct {
	shaper    font.Shaper
	ttFonts   map[string]*font.TrueTypeFont
	fallbacks []string
}

// shapedPiece is a piece of a line ready to draw.
type shapedPiece struct {
	key    string             // font key
	tt     *font.TrueTypeFont // nil for a standard font
	glyphs []fontglyph.Glyph  // shaped glyphs in visual order (TrueType)
	text   string             // text in visual order (standard font)
	x      float64            // offset from the start of the line, in points
	sp     glyphSpacing       // spacing after glyphs (TrueType)
	tc, tw float64            // letter and word spacing (standard font)
}

// shapedLine is a line of text laid out through a shaper.
type shapedLine struct {
	text   string // logical text, for /ActualText
	pieces []shapedPiece
	// marked reports that the line was shaped or reordered, so that its
	// drawn order differs from its text and it needs /ActualText.
	marked bool
}

// shapeInput returns the paragraph, the levels of the line and the line's
// range in the paragraph for a placed text node: from the paragraph a
// textshape.Span carries, or the node's own text resolved as a paragraph.
func shapeInput(s font.Shaper, node document.DocumentNode) (para []rune, levels []uint8, start, end int, ok bool) {
	switch n := node.(type) {
	case *textshape.Span:
		if n.Start < 0 || n.End > len(n.Para) || n.Start >= n.End || len(n.Levels) != len(n.Para) {
			return nil, nil, 0, 0, false
		}
		return n.Para, textshape.LineLevels(n.Para, n.Levels, n.Start, n.End, n.ParaLevel), n.Start, n.End, true
	case *document.Text:
		para = []rune(n.Content)
		if len(para) == 0 {
			return nil, nil, 0, 0, false
		}
		all, level := s.BidiLevels(para, n.TextStyle.Direction)
		if len(all) != len(para) {
			return nil, nil, 0, 0, false
		}
		return para, textshape.LineLevels(para, all, 0, len(para), level), 0, len(para), true
	}
	return nil, nil, 0, 0, false
}

// textOf returns the text of a placed text node.
func textOf(node document.DocumentNode) (*document.Text, bool) {
	switch n := node.(type) {
	case *textshape.Span:
		return &n.Text, true
	case *document.Text:
		return n, true
	}
	return nil, false
}

// faces returns the fonts a line in font primary is drawn with: primary
// followed by its fallbacks. It returns nil when gpdf has no metrics for
// primary.
func (e shapeEnv) faces(primary string) []textshape.Face {
	f := fallbackMetricsFont(primary, e.ttFonts)
	if f == nil {
		return nil
	}
	faces := []textshape.Face{{Key: primary, Font: f, TT: e.ttFonts[primary]}}
	if len(e.fallbacks) == 0 {
		return faces
	}
	keys := fontfallback.Keys(primary, e.fallbacks, func(k string) bool {
		_, ok := e.ttFonts[k]
		return ok
	})
	for _, k := range keys {
		faces = append(faces, textshape.Face{Key: k, Font: e.ttFonts[k], TT: e.ttFonts[k]})
	}
	return faces
}

// layoutLine splits para[start:end] into pieces, shapes them, and places
// them in visual order. It reports false when the line's font is unknown,
// so that the caller draws it as without a shaper.
func (e shapeEnv) layoutLine(para []rune, levels []uint8, start, end int, primary string, fontSize float64, style document.Style) (shapedLine, bool, error) {
	faces := e.faces(primary)
	if faces == nil {
		return shapedLine{}, false, nil
	}
	pieces := textshape.Split(para, levels, start, end, faces)
	if err := textshape.Shape(e.shaper, para, pieces, faces); err != nil {
		return shapedLine{}, false, err
	}
	pieceLevels := make([]uint8, len(pieces))
	for i, p := range pieces {
		pieceLevels[i] = p.Level
	}

	line := shapedLine{text: string(para[start:end]), pieces: make([]shapedPiece, 0, len(pieces))}
	x := 0.0
	for _, k := range textshape.Reorder(pieceLevels) {
		p := pieces[k]
		face := faces[p.Face]
		sp := placePiece(para, p, face, fontSize, style)
		sp.x = x
		x += pieceWidth(sp, face, fontSize)
		line.pieces = append(line.pieces, sp)
		if p.Glyphs != nil || p.Level%2 == 1 {
			line.marked = true
		}
	}
	return line, true, nil
}

// placePiece converts a piece of a line to what is drawn.
func placePiece(para []rune, p textshape.Piece, face textshape.Face, fontSize float64, style document.Style) shapedPiece {
	letter := style.LetterSpacing
	if letter != 0 && textshape.HasJoining(para[p.Start:p.End]) {
		letter = 0
	}
	sp := shapedPiece{key: face.Key, tt: face.TT}
	if p.Glyphs == nil {
		runes := append([]rune(nil), para[p.Start:p.End]...)
		if p.Level%2 == 1 {
			for a, b := 0, len(runes)-1; a < b; a, b = a+1, b-1 {
				runes[a], runes[b] = runes[b], runes[a]
			}
		}
		sp.tt = nil
		sp.text = string(runes)
		sp.tc, sp.tw = letter, style.WordSpacing
		return sp
	}
	texts := textshape.GlyphTexts(para, p)
	sp.glyphs = make([]fontglyph.Glyph, len(p.Glyphs))
	for i, g := range p.Glyphs {
		sp.glyphs[i] = fontglyph.Glyph{ID: g.ID, Text: texts[i], XAdvance: g.XAdvance, XOffset: g.XOffset, YOffset: g.YOffset}
	}
	sp.sp = glyphSpacing{letter: letter, word: style.WordSpacing}
	return sp
}

// pieceWidth returns how far drawing a piece moves the pen, in points.
func pieceWidth(p shapedPiece, face textshape.Face, fontSize float64) float64 {
	if p.tt == nil {
		w := font.MeasureString(face.Font, p.text, fontSize)
		w += p.tc * float64(utf8.RuneCountInString(p.text))
		w += p.tw * float64(strings.Count(p.text, " "))
		return w
	}
	upem := p.tt.Metrics().UnitsPerEm
	if upem <= 0 {
		return 0
	}
	var w float64
	for i, g := range p.glyphs {
		w += float64(g.XAdvance)*fontSize/float64(upem) + p.sp.after(p.glyphs, i)
	}
	return w
}

// writeShapedLine writes a line laid out by layoutLine at PDF coordinates
// (x, y). res returns the resource name of a font key and sim whether to
// simulate bold and italic for it.
func writeShapedLine(buf *strings.Builder, line shapedLine, x, y, fontSize float64, style document.Style, res func(key string) (string, error), sim func(key string) (bold, italic bool)) error {
	if line.marked {
		fmt.Fprintf(buf, "/Span <</ActualText <%s>>> BDC\n", utf16BEHex(line.text))
	}
	buf.WriteString(style.Color.FillColorCmd())
	buf.WriteByte('\n')
	for _, p := range line.pieces {
		resName, err := res(p.key)
		if err != nil {
			return err
		}
		bold, italic := sim(p.key)
		if bold {
			buf.WriteString(style.Color.StrokeColorCmd())
			buf.WriteByte('\n')
			fmt.Fprintf(buf, "%g w\n", fontSize*0.03)
		}
		fmt.Fprintf(buf, "BT\n/%s %g Tf\n", resName, fontSize)
		if bold {
			buf.WriteString("2 Tr\n")
		}
		if italic {
			fmt.Fprintf(buf, "1 0 0.2126 1 %g %g Tm\n", x+p.x, y)
		} else {
			fmt.Fprintf(buf, "%g %g Td\n", x+p.x, y)
		}
		if p.tt != nil {
			writeGlyphs(buf, p.tt, p.tt.Metrics().UnitsPerEm, p.glyphs, fontSize, p.sp)
		} else {
			writeStandardPiece(buf, p)
		}
		if bold {
			buf.WriteString("0 Tr\n")
		}
		buf.WriteString("ET\n")
	}
	if line.marked {
		buf.WriteString("EMC\n")
	}
	return nil
}

// writeStandardPiece writes the text of a piece in a standard font.
func writeStandardPiece(buf *strings.Builder, p shapedPiece) {
	if p.tw != 0 {
		fmt.Fprintf(buf, "%g Tw\n", p.tw)
	}
	if p.tc != 0 {
		fmt.Fprintf(buf, "%g Tc\n", p.tc)
	}
	fmt.Fprintf(buf, "(%s) Tj\n", escapeStringPDF(p.text))
	if p.tc != 0 {
		buf.WriteString("0 Tc\n")
	}
	if p.tw != 0 {
		buf.WriteString("0 Tw\n")
	}
}

// SetShaper sets the text shaper used to draw text (see
// template.WithShaper). The font resolver used for layout must use the
// same shaper so that text is measured as it is drawn.
func (r *PDFRenderer) SetShaper(s font.Shaper) {
	r.shaper = s
}

// renderShaped draws a placed text node through the shaper. It reports
// false when the node is drawn as without a shaper instead.
func (r *PDFRenderer) renderShaped(node document.DocumentNode, pos document.Point, style document.Style) (bool, error) {
	para, levels, start, end, ok := shapeInput(r.shaper, node)
	if !ok {
		return false, nil
	}
	fontSize := style.FontSize
	if fontSize <= 0 {
		fontSize = 12
	}
	fontName, _, simBold, simItalic := r.resolveTextFont(style)
	env := shapeEnv{shaper: r.shaper, ttFonts: r.ttFonts, fallbacks: r.fallbacks}
	line, ok, err := env.layoutLine(para, levels, start, end, fontName, fontSize, style)
	if err != nil || !ok {
		return false, err
	}
	sim := func(key string) (bool, bool) {
		if key == fontName {
			return simBold, simItalic
		}
		return fallbackSimulation(key, style)
	}
	var buf strings.Builder
	if err := writeShapedLine(&buf, line, pos.X, r.pageHeight-pos.Y-fontSize, fontSize, style, r.ensureFont, sim); err != nil {
		return false, err
	}
	r.pageContent = append(r.pageContent, buf.String()...)
	return true, nil
}

// SetShaper sets the text shaper used to draw text (see
// [PDFRenderer.SetShaper]).
func (r *OverlayRenderer) SetShaper(s font.Shaper) {
	r.shaper = s
}

// renderShaped draws a placed text node through the shaper (see
// [PDFRenderer.renderShaped]).
func (r *OverlayRenderer) renderShaped(node document.DocumentNode, pos document.Point, style document.Style) (bool, error) {
	para, levels, start, end, ok := shapeInput(r.shaper, node)
	if !ok {
		return false, nil
	}
	fontSize := style.FontSize
	if fontSize <= 0 {
		fontSize = 12
	}
	fontName, _ := r.resolveTextFont(style)
	env := shapeEnv{shaper: r.shaper, ttFonts: r.fonts, fallbacks: r.fallbacks}
	line, ok, err := env.layoutLine(para, levels, start, end, fontName, fontSize, style)
	if err != nil || !ok {
		return false, err
	}
	res := func(key string) (string, error) { return r.ensureFont(key), nil }
	noSim := func(string) (bool, bool) { return false, false }
	var buf strings.Builder
	if err := writeShapedLine(&buf, line, pos.X, r.pageHeight-pos.Y-fontSize, fontSize, style, res, noSim); err != nil {
		return false, err
	}
	r.content = append(r.content, buf.String()...)
	return true, nil
}
