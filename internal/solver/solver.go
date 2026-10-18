package solver

import (
	"errors"

	"tetris/internal/model"
)

var (
	ErrNoPieces = errors.New("no pieces")
	ErrTooBig   = errors.New("pieces do not fit in the biggest allowed square")
)

type board struct {
	size  int
	cells [][]rune
	seen  [][]int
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

// Solve finds the smallest square for the pieces. A maxSize of 0 means no limit.
func Solve(pieces []model.Piece, maxSize int) ([][]rune, error) {
	if len(pieces) == 0 {
		return nil, ErrNoPieces
	}
	size := 2
	for size*size < 4*len(pieces) {
		size++
	}
	twins := findTwins(pieces)
	for maxSize == 0 || size <= maxSize {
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
	return nil, ErrTooBig
}

type search struct {
	board  *board
	pieces []model.Piece
	twins  []int
	spots  []int
	spare  int
}

func (s *search) placeAll(index int) bool {
	if index == len(s.pieces) {
		return true
	}
	b := s.board
	piece := s.pieces[index]

	// Swapping two same-shaped pieces gives the same picture, so skip those tries.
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

// An empty area of k cells always leaves k%4 of them unused.
func (b *board) wastedCells() int {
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
