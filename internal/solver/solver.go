package solver

import (
	"errors"

	"tetris/internal/model"
)

var ErrNoPieces = errors.New("no pieces")

type board struct {
	size  int
	cells [][]rune
	seen  [][]int // seen[row][col] == round means the cell was already counted
	round int
}

func newBoard(size int) *board {
	b := &board{size: size, cells: make([][]rune, size), seen: make([][]int, size)}
	for row := 0; row < size; row++ {
		b.cells[row] = make([]rune, size)
		b.seen[row] = make([]int, size)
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
	twins := findTwins(pieces)
	// A big enough square always works, so this loop ends.
	for {
		s := &search{
			board:  newBoard(size),
			pieces: pieces,
			twins:  twins,
			spots:  make([]int, len(pieces)),
			spare:  size*size - 4*len(pieces),
		}
		if s.placeAll(0) {
			return s.board.cells, nil
		}
		size++
	}
}

// search holds what placeAll needs while it tries one square size.
type search struct {
	board  *board
	pieces []model.Piece
	twins  []int // twins[i] is the last earlier piece with the same shape, or -1
	spots  []int // spots[i] is where piece i is placed, as row*size + col
	spare  int   // how many cells can stay empty in this square
}

// placeAll tries to put pieces[index:] on the board.
// If a piece does not fit anywhere, it goes back and moves the one before it.
func (s *search) placeAll(index int) bool {
	if index == len(s.pieces) {
		return true
	}
	b := s.board
	piece := s.pieces[index]

	// Two pieces with the same shape can swap places and give the same picture,
	// so a twin only needs to try spots after the earlier one.
	first := 0
	if twin := s.twins[index]; twin >= 0 {
		first = s.spots[twin] + 1
	}

	for spot := first; spot < b.size*b.size; spot++ {
		row, col := spot/b.size, spot%b.size
		if !b.canPlace(piece, row, col) {
			continue
		}
		b.fill(piece, row, col, piece.Label)
		s.spots[index] = spot
		if b.wastedCells() <= s.spare && s.placeAll(index+1) {
			return true
		}
		b.fill(piece, row, col, '.')
	}
	return false
}

// findTwins tells, for each piece, which earlier piece has the same shape.
func findTwins(pieces []model.Piece) []int {
	twins := make([]int, len(pieces))
	for i := range pieces {
		twins[i] = -1
		for j := i - 1; j >= 0; j-- {
			if sameShape(pieces[i], pieces[j]) {
				twins[i] = j
				break
			}
		}
	}
	return twins
}

// sameShape works because the parser moves every piece to the top left
// and sorts its cells.
func sameShape(a, b model.Piece) bool {
	if len(a.Cells) != len(b.Cells) {
		return false
	}
	for i := range a.Cells {
		if a.Cells[i] != b.Cells[i] {
			return false
		}
	}
	return true
}

// wastedCells counts empty cells that no piece can ever use.
// Each piece fills 4 cells inside one empty area, so an area of
// 6 cells can hold one piece at most and 2 cells are lost.
func (b *board) wastedCells() int {
	// A new round number marks every cell as not seen, without clearing the grid.
	b.round++
	wasted := 0
	for row := 0; row < b.size; row++ {
		for col := 0; col < b.size; col++ {
			if b.cells[row][col] == '.' && b.seen[row][col] != b.round {
				wasted += b.areaSize(row, col) % 4
			}
		}
	}
	return wasted
}

// areaSize counts the empty cells connected to (row, col).
func (b *board) areaSize(row, col int) int {
	count := 0
	todo := []model.Point{{R: row, C: col}}
	b.seen[row][col] = b.round
	for len(todo) > 0 {
		cell := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		count++
		for _, next := range []model.Point{
			{R: cell.R - 1, C: cell.C}, {R: cell.R + 1, C: cell.C},
			{R: cell.R, C: cell.C - 1}, {R: cell.R, C: cell.C + 1},
		} {
			if next.R < 0 || next.C < 0 || next.R >= b.size || next.C >= b.size {
				continue
			}
			if b.cells[next.R][next.C] == '.' && b.seen[next.R][next.C] != b.round {
				b.seen[next.R][next.C] = b.round
				todo = append(todo, next)
			}
		}
	}
	return count
}
