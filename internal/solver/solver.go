package solver

import (
	"errors"

	"tetris/internal/model"
)

var ErrNoPieces = errors.New("no pieces")

type board struct {
	size  int
	cells [][]rune
}

func newBoard(size int) *board {
	b := &board{size: size, cells: make([][]rune, size)}
	for row := 0; row < size; row++ {
		b.cells[row] = make([]rune, size)
		for col := 0; col < size; col++ {
			b.cells[row][col] = '.'
		}
	}
	return b
}

func (b *board) canPlace(piece model.Piece, row, col int) bool {
	for _, cell := range piece.Cells {
		r, c := row+cell.R, col+cell.C
		if r >= b.size || c >= b.size {
			return false
		}
		if b.cells[r][c] != '.' {
			return false
		}
	}
	return true
}

func (b *board) fill(piece model.Piece, row, col int, letter rune) {
	for _, cell := range piece.Cells {
		b.cells[row+cell.R][col+cell.C] = letter
	}
}

// Solve finds the smallest square that holds all the pieces.
// Pieces keep their shape (no turning or flipping) and are placed
// in the order given, each one as high and as far left as possible.
func Solve(pieces []model.Piece) ([][]rune, error) {
	if len(pieces) == 0 {
		return nil, ErrNoPieces
	}
	// The square needs at least 4 cells per piece.
	size := 2
	for size*size < 4*len(pieces) {
		size++
	}
	// A big enough square always works, so this loop ends.
	for {
		b := newBoard(size)
		if placeAll(b, pieces, 0) {
			return b.cells, nil
		}
		size++
	}
}

// placeAll tries to put pieces[index:] on the board.
// If a piece does not fit anywhere, it goes back and moves the one before it.
func placeAll(b *board, pieces []model.Piece, index int) bool {
	if index == len(pieces) {
		return true
	}
	piece := pieces[index]
	for row := 0; row < b.size; row++ {
		for col := 0; col < b.size; col++ {
			if !b.canPlace(piece, row, col) {
				continue
			}
			b.fill(piece, row, col, piece.Label)
			if placeAll(b, pieces, index+1) {
				return true
			}
			b.fill(piece, row, col, '.')
		}
	}
	return false
}
