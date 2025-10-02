package model

import "sort"

// Point is a board coordinate (row, col).
type Point struct{ R, C int }

// Piece holds 4 relative points and a display label.
type Piece struct {
	Cells []Point
	Label rune
}

// Normalize shifts cells to top-left origin and sorts them.
func Normalize(cells []Point) []Point {
	minR, minC := 1<<30, 1<<30
	for _, p := range cells {
		if p.R < minR { minR = p.R }
		if p.C < minC { minC = p.C }
	}
	out := make([]Point, len(cells))
	for i, p := range cells {
		out[i] = Point{R: p.R - minR, C: p.C - minC}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].R != out[j].R { return out[i].R < out[j].R }
		return out[i].C < out[j].C
	})
	return out
}

// Key produces a stable string key for a cell set.
func Key(cells []Point) string {
	s := make([]byte, 0, len(cells)*4)
	for _, p := range cells {
		s = append(s, byte(p.R), ',', byte(p.C), ';')
	}
	return string(s)
}
