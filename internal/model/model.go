package model

import "sort"

// Point is a row and column.
type Point struct{ R, C int }

// Piece is the cells of one tetromino and its letter.
type Piece struct {
	Cells []Point
	Label rune
}

// Normalize moves the cells to the top left and sorts them.
func Normalize(cells []Point) []Point {
	minR, minC := 1<<30, 1<<30
	for _, p := range cells {
		if p.R < minR {
			minR = p.R
		}
		if p.C < minC {
			minC = p.C
		}
	}
	out := make([]Point, len(cells))
	for i, p := range cells {
		out[i] = Point{R: p.R - minR, C: p.C - minC}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].R != out[j].R {
			return out[i].R < out[j].R
		}
		return out[i].C < out[j].C
	})
	return out
}
