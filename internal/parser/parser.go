package parser

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"tetris/internal/model"
)

var (
	ErrFormat    = errors.New("bad file format")
	ErrTetromino = errors.New("bad tetromino format")
)

// ParseFile loads tetromino blocks from path and validates each.
func ParseFile(path string) ([]model.Piece, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, ErrFormat
	}
	defer f.Close()

	// Read all lines and split blocks by blank line.
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		// keep raw; allow blank lines
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return nil, ErrFormat
	}

	blocks := splitBlocks(lines)
	if len(blocks) == 0 {
		return nil, ErrFormat
	}
	pieces := make([]model.Piece, 0, len(blocks))
	for i, b := range blocks {
		cells, err := parseTetromino(b)
		if err != nil {
			return nil, fmt.Errorf("%w at block %d: %v", ErrTetromino, i+1, err)
		}
		pieces = append(pieces, model.Piece{Cells: cells})
	}
	return pieces, nil
}

func splitBlocks(lines []string) [][]string {
	var blocks [][]string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			blocks = append(blocks, cur)
			cur = nil
		}
	}
	for _, ln := range lines {
		if strings.TrimSpace(ln) == "" {
			flush()
			continue
		}
		cur = append(cur, ln)
	}
	flush()
	return blocks
}

// parseTetromino expects exactly 4 lines of 4 chars, with '#' or '.',
// exactly four '#' in total, and connectivity via 4-neighbors.
func parseTetromino(lines []string) ([]model.Point, error) {
	if len(lines) != 4 {
		return nil, fmt.Errorf("expected 4 lines, got %d", len(lines))
	}
	cells := make([]model.Point, 0, 4)
	for r := 0; r < 4; r++ {
		ln := lines[r]
		if len(ln) != 4 {
			return nil, fmt.Errorf("line %d must have 4 chars", r+1)
		}
		for c := 0; c < 4; c++ {
			switch ln[c] {
			case '#':
				cells = append(cells, model.Point{R: r, C: c})
			case '.':
				// ok
			default:
				return nil, fmt.Errorf("invalid char at (%d,%d)", r+1, c+1)
			}
		}
	}
	if len(cells) != 4 {
		return nil, fmt.Errorf("needs exactly 4 '#' cells, got %d", len(cells))
	}
	if !isConnected(cells) {
		return nil, fmt.Errorf("cells not 4-connected")
	}
	return model.Normalize(cells), nil
}

func isConnected(cells []model.Point) bool {
	type key struct{ r, c int }
	m := map[key]bool{}
	for _, p := range cells {
		m[key{p.R, p.C}] = true
	}
	// BFS
	q := []model.Point{cells[0]}
	seen := map[key]bool{{cells[0].R, cells[0].C}: true}
	for i := 0; i < len(q); i++ {
		p := q[i]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := key{p.R + d[0], p.C + d[1]}
			if m[n] && !seen[n] {
				seen[n] = true
				q = append(q, model.Point{R: n.r, C: n.c})
			}
		}
	}
	return len(seen) == 4
}
