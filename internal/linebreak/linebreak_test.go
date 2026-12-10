package linebreak_test

import (
	"reflect"
	"testing"

	"github.com/gpdf-dev/gpdf/internal/linebreak"
	_ "github.com/gpdf-dev/gpdf/pdf/font" // registers the implementation
)

func TestBreak(t *testing.T) {
	runes := []rune("ab cd")
	widths := []float64{1, 1, 1, 5, 5}
	got := linebreak.Break(runes, func(i int) float64 { return widths[i] }, 4)
	if want := []string{"ab", "c", "d"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Break = %q, want %q", got, want)
	}
	if got := linebreak.Break(nil, nil, 4); !reflect.DeepEqual(got, []string{""}) {
		t.Errorf("Break(nil) = %q", got)
	}
}
