package testshaper

import (
	"errors"
	"reflect"
	"testing"

	"github.com/gpdf-dev/gpdf/pdf/font"
)

func TestBidiLevels(t *testing.T) {
	s := &Shaper{}
	for _, tc := range []struct {
		text      string
		dir       font.Direction
		levels    []uint8
		paraLevel uint8
	}{
		{"ab", font.DirectionAuto, []uint8{0, 0}, 0},
		{"اب cd", font.DirectionAuto, []uint8{1, 1, 1, 2, 2}, 1},
		{"ab اب", font.DirectionAuto, []uint8{0, 0, 0, 1, 1}, 0},
		{"اب 12", font.DirectionRTL, []uint8{1, 1, 1, 2, 2}, 1},
		{"ab 12", font.DirectionLTR, []uint8{0, 0, 0, 0, 0}, 0},
		{"12 ab", font.DirectionRTL, []uint8{2, 2, 1, 2, 2}, 1},
		{"اب", font.DirectionLTR, []uint8{1, 1}, 0},
		{" ", font.DirectionAuto, []uint8{0}, 0},
	} {
		levels, para := s.BidiLevels([]rune(tc.text), tc.dir)
		if !reflect.DeepEqual(levels, tc.levels) || para != tc.paraLevel {
			t.Errorf("BidiLevels(%q, %v) = %v, %d; want %v, %d", tc.text, tc.dir, levels, para, tc.levels, tc.paraLevel)
		}
	}
}

func TestShape(t *testing.T) {
	s := &Shaper{
		GIDs:      map[rune]uint16{'a': 1, 'b': 2, 'c': 3},
		Advances:  map[uint16]int{1: 100},
		Ligatures: map[string]uint16{"bc": 9},
		Marks:     map[uint16][2]int{3: {-50, 200}},
		Fail:      "Bad",
	}
	para := []rune("xabca")
	got, err := s.Shape(font.ShapeRun{Paragraph: para, Start: 1, End: 4, Direction: font.DirectionLTR})
	if err != nil {
		t.Fatal(err)
	}
	want := []font.Glyph{{ID: 1, Cluster: 1, XAdvance: 100}, {ID: 9, Cluster: 2, XAdvance: 500}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Shape = %v, want %v", got, want)
	}

	got, _ = s.Shape(font.ShapeRun{Paragraph: para, Start: 3, End: 5, Direction: font.DirectionRTL})
	want = []font.Glyph{{ID: 1, Cluster: 4, XAdvance: 100}, {ID: 3, Cluster: 3, XOffset: -50, YOffset: 200}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Shape RTL = %v, want %v", got, want)
	}

	if _, err := s.Shape(font.ShapeRun{Face: font.ShapeFace{Key: "Bad"}}); !errors.Is(err, ErrShape) {
		t.Errorf("Shape with failing face: err = %v", err)
	}
	if n := len(s.Runs()); n != 3 {
		t.Errorf("recorded %d runs, want 3", n)
	}
	s.Reset()
	if n := len(s.Runs()); n != 0 {
		t.Errorf("after Reset: %d runs", n)
	}
}
