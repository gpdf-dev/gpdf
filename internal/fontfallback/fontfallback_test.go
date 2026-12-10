package fontfallback

import (
	"reflect"
	"testing"

	"github.com/gpdf-dev/gpdf/internal/testfont"
	"github.com/gpdf-dev/gpdf/pdf/font"
)

func TestSuffix(t *testing.T) {
	for key, want := range map[string]string{
		"Roboto":             "",
		"Roboto-Bold":        "-Bold",
		"Roboto-Italic":      "-Italic",
		"Roboto-BoldItalic":  "-BoldItalic",
		"Helvetica-Bold":     "-Bold",
		"-Bold":              "",
		"NotoSansJP-Regular": "",
	} {
		if got := Suffix(key); got != want {
			t.Errorf("Suffix(%q) = %q, want %q", key, got, want)
		}
	}
}

func TestKeys(t *testing.T) {
	registered := map[string]bool{
		"Latin": true, "Latin-Bold": true,
		"JP": true, "JP-Bold": true,
		"KR":    true,
		"Emoji": true,
	}
	has := func(k string) bool { return registered[k] }

	tests := []struct {
		primary  string
		families []string
		want     []string
	}{
		{"Latin", []string{"JP", "KR"}, []string{"JP", "KR"}},
		{"Latin-Bold", []string{"JP", "KR"}, []string{"JP-Bold", "KR"}},           // variant when registered
		{"Latin-Italic", []string{"JP"}, []string{"JP"}},                          // base when not
		{"Latin", []string{"Missing", "JP", "JP"}, []string{"JP"}},                // unregistered and duplicates skipped
		{"JP", []string{"JP", "Emoji"}, []string{"Emoji"}},                        // primary itself skipped
		{"Helvetica-Bold", []string{"JP", "Emoji"}, []string{"JP-Bold", "Emoji"}}, // standard primary
		{"Latin", nil, nil},
	}
	for _, tt := range tests {
		if got := Keys(tt.primary, tt.families, has); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Keys(%q, %v) = %v, want %v", tt.primary, tt.families, got, tt.want)
		}
	}
}

func TestSplit(t *testing.T) {
	// Font 0 covers ASCII, font 1 covers Japanese, font 2 covers 😀.
	covers := func(i int, r rune) bool {
		switch i {
		case 0:
			return r < 0x80
		case 1:
			return r >= 0x3000 && r < 0xA000
		default:
			return r == '😀'
		}
	}
	tests := []struct {
		text string
		want []Run
	}{
		{"", nil},
		{"Hello", []Run{{0, "Hello"}}},
		{"Hello 世界 ok", []Run{{0, "Hello "}, {1, "世界"}, {0, " ok"}}},
		{"日本語😀", []Run{{1, "日本語"}, {2, "😀"}}},
		{"aé", []Run{{0, "aé"}}}, // é is covered by no font: stays with the primary
		{"世é", []Run{{1, "世"}, {0, "é"}}},
	}
	for _, tt := range tests {
		if got := Split(tt.text, 3, covers); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Split(%q) = %v, want %v", tt.text, got, tt.want)
		}
	}
}

func TestCovers(t *testing.T) {
	std, _ := font.NewStandard14Font("Helvetica")
	if !Covers(std, 'A') || Covers(std, '日') {
		t.Error("standard font coverage follows its width table")
	}
	ttf, err := font.ParseTrueType(testfont.Build(2, []uint16{500, 600}, map[rune]uint16{'A': 1}))
	if err != nil {
		t.Fatal(err)
	}
	if !Covers(ttf, 'A') {
		t.Error("TrueType font should cover A")
	}
	// GlyphWidth reports the .notdef width for 日; Covers must not.
	if _, ok := ttf.GlyphWidth('日'); ok && Covers(ttf, '日') {
		t.Error("TrueType font must not cover a character mapped to .notdef")
	}
}

func TestPick(t *testing.T) {
	// Font 0 covers ASCII; font 1 covers Japanese, the space, U+0301 and
	// U+FE0F; font 2 covers only U+0301.
	covers := func(i int, r rune) bool {
		switch i {
		case 0:
			return r < 0x80
		case 1:
			return (r >= 0x3000 && r < 0xA000) || r == ' ' || r == 0x301 || r == 0xFE0F
		default:
			return r == 0x301
		}
	}
	tests := []struct {
		r          rune
		prev, want int
	}{
		{' ', -1, 0}, // start of text: first font that has it
		{' ', 0, 0},
		{' ', 1, 1},      // space stays in the font before it
		{' ', 2, 0},      // ... unless that font lacks it
		{0x301, 0, 1},    // mark: font 0 lacks it, first font that has it
		{0x301, 2, 2},    // mark stays with its base's font
		{0x301, 1, 1},    //
		{0xFE0F, 1, 1},   // variation selector
		{0x200D, 1, 0},   // ZWJ: nobody has it, primary
		{'A', 1, 0},      // ordinary characters do not stick
		{'日', 0, 1},      //
		{0x1F3FB, -1, 0}, // modifier nobody has: primary
		{'\u3000', 1, 1}, // ideographic space
	}
	for _, tt := range tests {
		if got := Pick(tt.r, tt.prev, 3, covers); got != tt.want {
			t.Errorf("Pick(%U, prev %d) = %d, want %d", tt.r, tt.prev, got, tt.want)
		}
	}

	runs := Split("日 本 A", 3, covers)
	want := []Run{{1, "日 本 "}, {0, "A"}}
	if !reflect.DeepEqual(runs, want) {
		t.Errorf("Split = %v, want %v", runs, want)
	}
}

func TestKeepsFont(t *testing.T) {
	for _, r := range []rune{' ', 0xA0, 0x3000, 0x200C, 0x200D, 0xFE00, 0xFE0F, 0xE0100, 0x1F3FB, 0x1F3FF, 0x0301, 0x064E, 0x0903, 0x20DD} {
		if !keepsFont(r) {
			t.Errorf("keepsFont(%U) = false, want true", r)
		}
	}
	for _, r := range []rune{'A', '日', 0x0627, '\n', 0x1F600} {
		if keepsFont(r) {
			t.Errorf("keepsFont(%U) = true, want false", r)
		}
	}
}
