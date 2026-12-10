package template

import (
	"sync"

	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/internal/fontfallback"
	"github.com/gpdf-dev/gpdf/internal/linebreak"
	"github.com/gpdf-dev/gpdf/internal/textshape"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

// WithShaper sets the text shaper used for complex scripts such as
// Arabic, Hebrew and the Indic scripts: it resolves the direction of each
// character (bidirectional text) and turns text into positioned glyphs
// (contextual forms, ligatures, mark positioning). gpdf itself has no
// external dependencies; a shaper usually wraps a shaping engine, for
// example go-text/typesetting or HarfBuzz.
//
// With a shaper, text in registered TrueType fonts is measured, wrapped
// and drawn through it, and each paragraph is laid out in its base
// direction (see [Direction]). Line breaking and font fallback stay with
// gpdf. Text in a standard font (e.g. Helvetica) is not shaped but is
// still reordered. Letter spacing is not applied to scripts whose letters
// join (Arabic, Syriac, Mongolian, ...), since it would break the joins.
//
// An error from the shaper makes Generate fail. Without a shaper, text is
// drawn left to right one glyph per character, as before, and [Direction]
// has no effect.
func WithShaper(s font.Shaper) Option {
	return func(c *Config) { c.shaper = s }
}

// Direction sets the base direction of a paragraph. It takes effect only
// when a shaper is set with [WithShaper]. The default,
// document.DirectionAuto, takes the direction from the first strong
// character. Alignment does not follow the direction: right-to-left text
// is usually also set with [AlignRight].
func Direction(d document.TextDirection) TextOption {
	return func(s *document.Style) { s.Direction = d }
}

// RTL sets a right-to-left paragraph. It is shorthand for
// Direction(document.DirectionRTL) and, like [Direction], takes effect only
// when a shaper is set with [WithShaper]. It does not change alignment;
// combine it with [AlignRight].
func RTL() TextOption {
	return Direction(document.DirectionRTL)
}

// TextShaper returns the shaper set with WithShaper, or nil. Layout and
// overlay rendering read it so that they shape text as layout measured it.
func (r *builtinFontResolver) TextShaper() font.Shaper { return r.shaper }

// shapeCacheKey identifies the measurement of a text in a font.
type shapeCacheKey struct {
	font, text string
}

// shapeCache holds per-rune advances of shaped text, in ems, so that
// layout, which measures the same words and lines repeatedly, calls the
// shaper once per text.
type shapeCache struct {
	mu  sync.Mutex
	adv map[shapeCacheKey][]float64
}

// shapeFaces returns the faces text in font key is drawn with: the font
// itself followed by its fallbacks. It returns nil when gpdf has no
// metrics for the font or when none of the faces is a TrueType font, so
// that there is nothing to shape.
func (r *builtinFontResolver) shapeFaces(key string) []textshape.Face {
	primary := r.metricsFont(key)
	if primary == nil {
		return nil
	}
	faces := []textshape.Face{{Key: key, Font: primary, TT: r.fonts[key]}}
	if len(r.fallbacks) > 0 {
		keys := fontfallback.Keys(key, r.fallbacks, func(k string) bool {
			_, ok := r.fonts[k]
			return ok
		})
		for _, k := range keys {
			faces = append(faces, textshape.Face{Key: k, Font: r.fonts[k], TT: r.fonts[k]})
		}
	}
	for _, f := range faces {
		if f.TT != nil {
			return faces
		}
	}
	return nil
}

// shapedAdvances returns the advance of each rune of text in font key, in
// ems, measured through the shaper. It reports false when there is no
// shaper or nothing to shape, and when the shaper fails: the text is then
// measured as without a shaper, and drawing it reports the error.
func (r *builtinFontResolver) shapedAdvances(key, text string) ([]float64, bool) {
	if r.shaper == nil || text == "" {
		return nil, false
	}
	ck := shapeCacheKey{font: key, text: text}
	r.shapeCache.mu.Lock()
	adv, ok := r.shapeCache.adv[ck]
	r.shapeCache.mu.Unlock()
	if ok {
		return adv, adv != nil
	}

	adv = r.shape(key, text)
	r.shapeCache.mu.Lock()
	if r.shapeCache.adv == nil {
		r.shapeCache.adv = make(map[shapeCacheKey][]float64)
	}
	r.shapeCache.adv[ck] = adv
	r.shapeCache.mu.Unlock()
	return adv, adv != nil
}

// shape measures text in font key through the shaper; see shapedAdvances.
func (r *builtinFontResolver) shape(key, text string) []float64 {
	faces := r.shapeFaces(key)
	if faces == nil {
		return nil
	}
	runes := []rune(text)
	levels, _ := r.shaper.BidiLevels(runes, font.DirectionAuto)
	if len(levels) != len(runes) {
		return nil
	}
	pieces := textshape.Split(runes, levels, 0, len(runes), faces)
	if err := textshape.Shape(r.shaper, runes, pieces, faces); err != nil {
		return nil
	}
	return textshape.Advances(runes, 0, len(runes), pieces, faces)
}

// shapedMeasure returns the width of text in font key at size, measured
// through the shaper, and whether it was.
func (r *builtinFontResolver) shapedMeasure(key, text string, size float64) (float64, bool) {
	adv, ok := r.shapedAdvances(key, text)
	if !ok {
		return 0, false
	}
	var w float64
	for _, a := range adv {
		w += a
	}
	return w * size, true
}

// shapedLineBreak wraps text in font key with the widths measured through
// the shaper, and reports whether it did.
func (r *builtinFontResolver) shapedLineBreak(key, text string, size, maxWidth float64) ([]string, bool) {
	adv, ok := r.shapedAdvances(key, text)
	if !ok {
		return nil, false
	}
	return linebreak.Break([]rune(text), func(i int) float64 { return adv[i] * size }, maxWidth), true
}
