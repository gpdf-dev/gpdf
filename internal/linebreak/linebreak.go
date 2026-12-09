// Package linebreak gives gpdf's layout access to the line breaker of
// package font with a width per character position, for text whose
// characters are measured with different fonts (font fallback). Package
// font registers its implementation here, so the line-breaking rules stay
// in one place without new public API.
package linebreak

var impl func(runes []rune, width func(i int) float64, maxWidth float64) []string

// Register installs the implementation. It is called once by package font
// during initialization.
func Register(f func(runes []rune, width func(i int) float64, maxWidth float64) []string) {
	impl = f
}

// Break splits runes into lines no wider than maxWidth, with the same
// rules as font.LineBreak (spaces, CJK, kinsoku, newlines). width returns
// the width in points of runes[i].
func Break(runes []rune, width func(i int) float64, maxWidth float64) []string {
	return impl(runes, width, maxWidth)
}
