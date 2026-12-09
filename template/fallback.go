package template

import (
	"github.com/gpdf-dev/gpdf/internal/fontfallback"
	"github.com/gpdf-dev/gpdf/internal/linebreak"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

// WithFallbackFonts lists registered font families to use, in order, for
// characters the requested font has no glyph for: Japanese text inside a
// Latin-only font, symbols or emoji, or Latin text in a font that lacks
// it. Each character is drawn with the first font that has it, so text is
// measured, wrapped and drawn with the right font without splitting it
// into separate elements.
//
// The requested font may be a registered TrueType font or one of the
// standard fonts (e.g. Helvetica); fallback families must be registered
// with [WithFont]. A fallback family is used in the same face as the
// requested font: when bold text is set in "Roboto-Bold", the fallback is
// "NotoSansJP-Bold" if registered. Otherwise (including when the requested
// font itself has no bold face) the base family is used, with bold and
// italic simulated.
//
// A combining mark, ZWJ/ZWNJ, variation selector or emoji modifier, and a
// space, stays in the font of the character before it when that font has
// it, so that a cluster is never split across fonts. A character no font
// has is drawn as the requested font's missing glyph, as without this
// option.
func WithFallbackFonts(families ...string) Option {
	return func(c *Config) {
		c.fallbackFonts = append([]string(nil), families...)
	}
}

// fallbackChain returns the fonts used for text in the font registered or
// resolved as key: the font itself followed by its fallbacks. It returns
// nil when no fallback applies (none configured, none registered, or a
// primary font gpdf has no metrics for).
func (r *builtinFontResolver) fallbackChain(key string) []font.Font {
	if len(r.fallbacks) == 0 {
		return nil
	}
	primary := r.metricsFont(key)
	if primary == nil {
		return nil
	}
	keys := fontfallback.Keys(key, r.fallbacks, func(k string) bool {
		_, ok := r.fonts[k]
		return ok
	})
	if len(keys) == 0 {
		return nil
	}
	chain := make([]font.Font, 0, len(keys)+1)
	chain = append(chain, primary)
	for _, k := range keys {
		chain = append(chain, r.fonts[k])
	}
	return chain
}

// fallbackFont returns the measuring font for text in the font resolved as
// key, or nil when no fallback applies. Results are cached per key.
func (r *builtinFontResolver) fallbackFont(key string) *fallbackFont {
	if len(r.fallbacks) == 0 {
		return nil
	}
	r.fallbackMu.Lock()
	defer r.fallbackMu.Unlock()
	if ff, ok := r.fallbackCache[key]; ok {
		return ff
	}
	var ff *fallbackFont
	if chain := r.fallbackChain(key); chain != nil {
		ff = newFallbackFont(chain)
	}
	if r.fallbackCache == nil {
		r.fallbackCache = make(map[string]*fallbackFont)
	}
	r.fallbackCache[key] = ff
	return ff
}

// metricsFont returns the font whose metrics measure text in the font
// resolved as key: a registered TrueType font or a standard font.
func (r *builtinFontResolver) metricsFont(key string) font.Font {
	if ttf, ok := r.fonts[key]; ok {
		return ttf
	}
	if std, ok := font.NewStandard14Font(key); ok {
		return std
	}
	return nil
}

// fallbackFont measures and wraps text drawn with a chain of fonts: the
// requested font followed by its fallbacks. Each character is measured
// with the font that draws it, chosen as the renderer chooses it
// ([fontfallback.Pick]), so layout and drawing agree.
type fallbackFont struct {
	chain []font.Font
}

func newFallbackFont(chain []font.Font) *fallbackFont {
	return &fallbackFont{chain: chain}
}

func (f *fallbackFont) covers(i int, r rune) bool {
	return fontfallback.Covers(f.chain[i], r)
}

// measure returns the width of text in points at size.
func (f *fallbackFont) measure(text string, size float64) float64 {
	var w float64
	for _, run := range fontfallback.Split(text, len(f.chain), f.covers) {
		w += font.MeasureString(f.chain[run.Font], run.Text, size)
	}
	return w
}

// lineBreak splits text into lines no wider than maxWidth, with the rules
// of [font.LineBreak].
func (f *fallbackFont) lineBreak(text string, size, maxWidth float64) []string {
	runes := []rune(text)
	widths := make([]float64, len(runes))
	prev := -1
	for i, r := range runes {
		prev = fontfallback.Pick(r, prev, len(f.chain), f.covers)
		widths[i] = runeWidth(f.chain[prev], r, size)
	}
	return linebreak.Break(runes, func(i int) float64 { return widths[i] }, maxWidth)
}

// runeWidth returns the width of r in f at size as [font.MeasureString]
// measures it: a character f lacks takes the width of a space.
func runeWidth(f font.Font, r rune, size float64) float64 {
	upem := f.Metrics().UnitsPerEm
	if upem == 0 {
		return 0
	}
	w, ok := f.GlyphWidth(r)
	if !ok {
		w, _ = f.GlyphWidth(' ')
	}
	return float64(w) * size / float64(upem)
}

// FallbackFonts returns the configured fallback font families. The overlay
// renderer reads it so that it draws with the fonts layout measured with.
func (r *builtinFontResolver) FallbackFonts() []string { return r.fallbacks }
