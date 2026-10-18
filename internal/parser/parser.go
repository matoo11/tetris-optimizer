package parser

import (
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

// ParseFile reads tetrominoes from the file at path.
func ParseFile(path string) ([]model.Piece, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, ErrFormat
	}
	return Parse(string(data))
}

// Parse reads tetrominoes separated by one empty line.
func Parse(text string) ([]model.Piece, error) {
	// The example files of the subject end with one empty line, so allow it.
	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return nil, ErrFormat
	}
	lines := strings.Split(text, "\n")

	blocks, err := splitBlocks(lines)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrFormat, err)
	}

	pieces := make([]model.Piece, 0, len(blocks))
	for i, block := range blocks {
		cells, err := parseTetromino(block)
		if err != nil {
			return nil, fmt.Errorf("%w at block %d: %v", ErrTetromino, i+1, err)
		}
		pieces = append(pieces, model.Piece{Cells: cells})
	}
	return pieces, nil
}

func splitBlocks(lines []string) ([][]string, error) {
	var blocks [][]string
	i := 0
	for i < len(lines) {
		if i+4 > len(lines) {
			return nil, errors.New("last tetromino has less than 4 lines")
		}
		blocks = append(blocks, lines[i:i+4])
		i += 4

		if i == len(lines) {
			break
		}
		if lines[i] != "" {
			return nil, fmt.Errorf("line %d should be empty", i+1)
		}
		i++
		if i == len(lines) {
			return nil, errors.New("file ends with an empty line")
		}
	}
	return blocks, nil
}

func parseTetromino(lines []string) ([]model.Point, error) {
	cells := make([]model.Point, 0, 4)
	for row, line := range lines {
		if len(line) != 4 {
			return nil, fmt.Errorf("line %d must have 4 characters, got %d", row+1, len(line))
		}
		for col := 0; col < 4; col++ {
			switch line[col] {
			case '#':
				cells = append(cells, model.Point{R: row, C: col})
			case '.':
			default:
				return nil, fmt.Errorf("bad character %q at line %d, column %d", line[col], row+1, col+1)
			}
		}
	}
	if len(cells) != 4 {
		return nil, fmt.Errorf("needs exactly 4 '#', got %d", len(cells))
	}
	if !isConnected(cells) {
		return nil, errors.New("the '#' are not connected")
	}
	return model.Normalize(cells), nil
}

// Four connected cells always share at least 3 sides.
func isConnected(cells []model.Point) bool {
	touching := 0
	for i := 0; i < len(cells); i++ {
		for j := i + 1; j < len(cells); j++ {
			rowGap := cells[i].R - cells[j].R
			colGap := cells[i].C - cells[j].C
			if rowGap*rowGap+colGap*colGap == 1 {
				touching++
			}
		}
	}
	return touching >= 3
}
