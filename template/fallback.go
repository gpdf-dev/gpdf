package template

import (
	"github.com/gpdf-dev/gpdf/internal/fontfallback"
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
// Without this option, a character missing from the font is drawn as the
// font's missing glyph, as before.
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

// fallbackFont presents a chain of fonts as one [font.Font] for
// measurement and line breaking: each character takes its width from the
// first font that has a glyph for it. Widths are expressed in a common
// units-per-em (the least common multiple of the chain's), so they are
// exact for every font.
type fallbackFont struct {
	chain []font.Font
	upem  int   // common units per em
	scale []int // per font: upem / font's units per em
}

func newFallbackFont(chain []font.Font) *fallbackFont {
	upem := 1
	for _, f := range chain {
		if u := f.Metrics().UnitsPerEm; u > 0 {
			upem = lcm(upem, u)
		}
	}
	scale := make([]int, len(chain))
	for i, f := range chain {
		if u := f.Metrics().UnitsPerEm; u > 0 {
			scale[i] = upem / u
		}
	}
	return &fallbackFont{chain: chain, upem: upem, scale: scale}
}

// Name returns the name of the primary font.
func (f *fallbackFont) Name() string { return f.chain[0].Name() }

// Metrics returns the primary font's metrics in the common units per em.
func (f *fallbackFont) Metrics() font.Metrics {
	m := f.chain[0].Metrics()
	m.UnitsPerEm = f.upem
	return m
}

// GlyphWidth returns the width of r from the first font that has it, in
// the common units per em. When no font has r, it returns what the
// primary font returns, as without fallback.
func (f *fallbackFont) GlyphWidth(r rune) (int, bool) {
	for i, c := range f.chain {
		if f.scale[i] == 0 || !fontfallback.Covers(c, r) {
			continue
		}
		if w, ok := c.GlyphWidth(r); ok {
			return w * f.scale[i], true
		}
	}
	w, ok := f.chain[0].GlyphWidth(r)
	return w * f.scale[0], ok
}

// Encode is not used for measurement; it encodes with the primary font.
func (f *fallbackFont) Encode(text string) []byte { return f.chain[0].Encode(text) }

// Subset is not used for measurement; it subsets the primary font.
func (f *fallbackFont) Subset(runes []rune) ([]byte, error) { return f.chain[0].Subset(runes) }

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func lcm(a, b int) int { return a / gcd(a, b) * b }

// FallbackFonts returns the configured fallback font families. The overlay
// renderer reads it so that it draws with the fonts layout measured with.
func (r *builtinFontResolver) FallbackFonts() []string { return r.fallbacks }
