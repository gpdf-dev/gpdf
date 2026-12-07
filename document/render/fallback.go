package render

import (
	"strings"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/internal/fontfallback"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

// Font fallback: a line whose characters are not all in the requested font
// is split into runs, each drawn with the first font that has its
// characters. See template.WithFallbackFonts.

// fallbackFontsProvider is implemented by font resolvers that use fallback
// fonts for layout, so that overlay rendering can draw with the same ones.
type fallbackFontsProvider interface {
	FallbackFonts() []string
}

// textRun is a piece of a line drawn with a single font.
type textRun struct {
	key  string // font key: a registered TrueType family or a PDF font name
	text string
	x    float64 // offset of the run from the start of the line, in points
}

// splitFallbackRuns splits one line of text in the primary font into runs
// by font. It returns nil when the whole line uses the primary font, or
// when the primary font is neither a registered TrueType font nor a
// standard font, so that the caller draws the line as before.
func splitFallbackRuns(text, primary string, families []string, ttFonts map[string]*font.TrueTypeFont, fontSize float64, style document.Style) []textRun {
	primaryFont := fallbackMetricsFont(primary, ttFonts)
	if primaryFont == nil {
		return nil
	}
	keys := fontfallback.Keys(primary, families, func(k string) bool {
		_, ok := ttFonts[k]
		return ok
	})
	if len(keys) == 0 {
		return nil
	}
	chain := make([]font.Font, 0, len(keys)+1)
	chain = append(chain, primaryFont)
	for _, k := range keys {
		chain = append(chain, ttFonts[k])
	}

	parts := fontfallback.Split(text, len(chain), func(i int, r rune) bool {
		return fontfallback.Covers(chain[i], r)
	})
	if len(parts) == 1 && parts[0].Font == 0 {
		return nil
	}

	runs := make([]textRun, len(parts))
	x := 0.0
	for i, p := range parts {
		key := primary
		if p.Font > 0 {
			key = keys[p.Font-1]
		}
		runs[i] = textRun{key: key, text: p.Text, x: x}
		_, isTT := ttFonts[key]
		x += runAdvance(chain[p.Font], isTT, p.Text, fontSize, style)
	}
	return runs
}

// fallbackMetricsFont returns the font used to measure text in key: a
// registered TrueType font or a standard font, or nil.
func fallbackMetricsFont(key string, ttFonts map[string]*font.TrueTypeFont) font.Font {
	if ttf, ok := ttFonts[key]; ok {
		return ttf
	}
	if std, ok := font.NewStandard14Font(key); ok {
		return std
	}
	return nil
}

// runAdvance returns how far drawing text moves the pen: the glyph widths
// plus letter spacing (Tc) after every character and word spacing (Tw)
// after every space. Tw only applies to single-byte codes, so not to
// TrueType fonts, which gpdf writes with two-byte codes.
func runAdvance(f font.Font, isTrueType bool, text string, fontSize float64, style document.Style) float64 {
	w := font.MeasureString(f, text, fontSize)
	if style.LetterSpacing != 0 {
		w += style.LetterSpacing * float64(len([]rune(text)))
	}
	if style.WordSpacing != 0 && !isTrueType {
		w += style.WordSpacing * float64(strings.Count(text, " "))
	}
	return w
}

// fallbackSimulation reports whether a run in fallback font key must
// simulate bold or italic: the style asks for it and key is not a bold or
// italic face.
func fallbackSimulation(key string, style document.Style) (bold, italic bool) {
	suffix := fontfallback.Suffix(key)
	bold = style.FontWeight >= document.WeightBold && !strings.Contains(suffix, "Bold")
	italic = style.FontStyle == document.StyleItalic && !strings.Contains(suffix, "Italic")
	return bold, italic
}

// renderFallbackRuns draws the runs of one line. Runs in the primary font
// use its resolved simulation; runs in a fallback font simulate whatever
// style the fallback face lacks.
func (r *PDFRenderer) renderFallbackRuns(runs []textRun, primary string, pos document.Point, style document.Style, fontSize float64, simulateBold, simulateItalic bool) error {
	for _, run := range runs {
		bold, italic := simulateBold, simulateItalic
		if run.key != primary {
			bold, italic = fallbackSimulation(run.key, style)
		}
		p := document.Point{X: pos.X + run.x, Y: pos.Y}
		if err := r.renderTextRun(run.text, p, style, fontSize, run.key, run.key, bold, italic); err != nil {
			return err
		}
	}
	return nil
}
