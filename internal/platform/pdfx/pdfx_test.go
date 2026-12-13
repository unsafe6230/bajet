//go:build !pdf_oxide_stub

package pdfx

import "testing"

// TestPyRound pins Python's round-half-to-even behaviour.
//
// This is not pedantry: the row key is round(top / tolerance) * tolerance, so
// Go's default round-half-away-from-zero would move rows by a full tolerance
// every time top/tolerance landed exactly on .5 — silently changing which words
// share a line.
func TestPyRound(t *testing.T) {
	cases := []struct {
		in   float64
		want float64
	}{
		{25.5, 26}, // floor 25 is odd -> up to the even 26
		{26.5, 26}, // floor 26 is even -> stay
		{27.5, 28},
		{-2.5, -2}, // floor -3 is odd -> up to the even -2
		{-1.5, -2},
		{240.10 / 2, 120}, // a real row key from the corpus
		{0.0, 0},
	}

	for _, c := range cases {
		if got := pyRound(c.in); got != c.want {
			t.Errorf("pyRound(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

// TestPyRoundN guards the dedupe key. A regression here would either fail to
// collapse genuinely stacked glyphs or start merging distinct words.
func TestPyRoundN(t *testing.T) {
	cases := []struct {
		in   float64
		want float64
	}{
		{31.50, 31.5},
		{31.54, 31.5},
		{88.74, 88.7},
		{506.83, 506.8},
	}

	for _, c := range cases {
		if got := pyRoundN(c.in, 1); got != c.want {
			t.Errorf("pyRoundN(%v, 1) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestDescent(t *testing.T) {
	cases := []struct {
		font string
		want float64
		ok   bool
	}{
		{"BCASans-Regular", 0.26, true},
		{"ABCDEF+BCASans-Bold", 0.26, true},
		{"TTInterphases-Italic", 0.24, true},
		{"Comic-Sans", DefaultDescent, false},
	}

	for _, c := range cases {
		got, ok := Descent(c.font)
		if got != c.want || ok != c.ok {
			t.Errorf("Descent(%q) = (%v, %v), want (%v, %v)", c.font, got, ok, c.want, c.ok)
		}
	}
}

// TestResolveOverlapping checks that stacked glyphs collapse to the one drawn
// last, and that distinct positions survive.
func TestResolveOverlapping(t *testing.T) {
	in := []Char{
		{Text: "1", X0: 10.04, Top: 20.02},
		{Text: "2", X0: 30.00, Top: 20.00},
		{Text: "7", X0: 10.01, Top: 20.03}, // same rounded cell as "1"
	}

	out := resolveOverlappingChars(in)
	if len(out) != 2 {
		t.Fatalf("got %d chars, want 2: %+v", len(out), out)
	}
	if out[0].Text != "7" {
		t.Errorf("stacked char = %q, want the later one (\"7\")", out[0].Text)
	}
	if out[1].Text != "2" {
		t.Errorf("distinct char overwritten: %q", out[1].Text)
	}
}

// TestGroupRows checks the row partition, including the x0 ordering within a row.
func TestGroupRows(t *testing.T) {
	words := []Word{
		{Text: "D", X0: 90, Top: 100.1},
		{Text: "A", X0: 10, Top: 100.0},
		{Text: "C", X0: 50, Top: 100.2},
		{Text: "B", X0: 30, Top: 100.4},
	}

	rows := groupRows(testWordGroups(words), 2.0)
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1: %+v", len(rows), rows)
	}
	if rows[0].Content != "A B C D" {
		t.Errorf("content = %q, want %q", rows[0].Content, "A B C D")
	}

	// A word beyond the tolerance must form its own row.
	rows = groupRows(testWordGroups(append(words, Word{Text: "Z", X0: 10, Top: 104.0})), 2.0)
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if rows[1].Content != "Z" {
		t.Errorf("second row = %q, want %q", rows[1].Content, "Z")
	}
}
