package solver

import (
	"errors"
	"math"

	"tetris/internal/model"
)

var ErrNoSolution = errors.New("no solution")

type board struct {
	N     int
	cells [][]rune
}

func newBoard(n int) *board {
	b := &board{N: n, cells: make([][]rune, n)}
	for i := 0; i < n; i++ {
		row := make([]rune, n)
		for j := 0; j < n; j++ {
			row[j] = '.'
		}
		b.cells[i] = row
	}
	return b
}

func (b *board) canPlace(shape []model.Point, r, c int) bool {
	for _, p := range shape {
		rr, cc := r+p.R, c+p.C
		if rr < 0 || cc < 0 || rr >= b.N || cc >= b.N {
			return false
		}
		if b.cells[rr][cc] != '.' {
			return false
		}
	}
	return true
}

func (b *board) place(shape []model.Point, r, c int, ch rune) {
	for _, p := range shape {
		b.cells[r+p.R][c+p.C] = ch
	}
}

func (b *board) unplace(shape []model.Point, r, c int) {
	for _, p := range shape {
		b.cells[r+p.R][c+p.C] = '.'
	}
}

// Solve tries increasing board sizes until all pieces fit.
// Pieces are labeled in the order provided (A, B, C, ...).
// If an exact tiling is impossible, holes are allowed; we still minimize side.
func Solve(pieces []model.Piece) ([][]rune, error) {
	if len(pieces) == 0 {
		return nil, errors.New("no pieces")
	}
	area := 4 * len(pieces)
	n := int(math.Ceil(math.Sqrt(float64(area))))
	maxN := int(math.Max(float64(n), math.Sqrt(float64(area))+10)) + 20
	// Precompute orientations for each piece.
	orientations := make([][][]model.Point, len(pieces))
	for i := range pieces {
		orientations[i] = uniqueOrientations(pieces[i].Cells)
	}

	for side := n; side <= maxN; side++ {
		b := newBoard(side)
		if backtrack(0, pieces, orientations, b) {
			return b.cells, nil
		}
	}
	return nil, ErrNoSolution
}

func backtrack(i int, pieces []model.Piece, orients [][][]model.Point, b *board) bool {
	if i == len(pieces) {
		return true
	}
	ch := pieces[i].Label
	for _, shape := range orients[i] {
		// naive scan; could be improved with ordering/heuristics
		for r := 0; r < b.N; r++ {
			for c := 0; c < b.N; c++ {
				if b.canPlace(shape, r, c) {
					b.place(shape, r, c, ch)
					if backtrack(i+1, pieces, orients, b) {
						return true
					}
					b.unplace(shape, r, c)
				}
			}
		}
	}
	return false
}

func uniqueOrientations(cells []model.Point) [][]model.Point {
	rots := func(ps []model.Point) [][]model.Point {
		res := make([][]model.Point, 4)
		cur := ps
		for k := 0; k < 4; k++ {
			res[k] = model.Normalize(cur)
			// rotate 90°: (r,c) -> (c, -r)
			next := make([]model.Point, len(cur))
			for i, p := range cur {
				next[i] = model.Point{R: p.C, C: -p.R}
			}
			cur = next
		}
		return res
	}
	flip := func(ps []model.Point) []model.Point {
		out := make([]model.Point, len(ps))
		for i, p := range ps {
			out[i] = model.Point{R: p.R, C: -p.C}
		}
		return out
	}

	seen := map[string]bool{}
	var uniq [][]model.Point
	for _, base := range [][]model.Point{cells, flip(cells)} {
		for _, o := range rots(base) {
			key := model.Key(o)
			if !seen[key] {
				seen[key] = true
				uniq = append(uniq, o)
			}
		}
	}
	return uniq
}
