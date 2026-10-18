package parser

import (
	"errors"
	"testing"
)

func TestParseGoodInput(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		count int
	}{
		{"one piece", "#...\n#...\n#...\n#...\n", 1},
		{"one piece without last newline", "#...\n#...\n#...\n#...", 1},
		{"one empty line at the end", "#...\n#...\n#...\n#...\n\n", 1},
		{"two pieces", "#...\n#...\n#...\n#...\n\n....\n....\n..##\n..##\n", 2},
		{"square", "....\n.##.\n.##.\n....\n", 1},
		{"s shape", "....\n..##\n.##.\n....\n", 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pieces, err := Parse(test.text)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if len(pieces) != test.count {
				t.Fatalf("expected %d pieces, got %d", test.count, len(pieces))
			}
		})
	}
}

func TestParseBadFormat(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{"empty file", ""},
		{"only a newline", "\n"},
		{"empty line at the start", "\n#...\n#...\n#...\n#...\n"},
		{"two empty lines at the end", "#...\n#...\n#...\n#...\n\n\n"},
		{"two empty lines between pieces", "#...\n#...\n#...\n#...\n\n\n####\n....\n....\n....\n"},
		{"no empty line between pieces", "#...\n#...\n#...\n#...\n####\n....\n....\n....\n"},
		{"spaces on the empty line", "#...\n#...\n#...\n#...\n  \n####\n....\n....\n....\n"},
		{"only 3 lines", "#...\n#...\n##..\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse(test.text)
			if !errors.Is(err, ErrFormat) {
				t.Fatalf("expected ErrFormat, got %v", err)
			}
		})
	}
}

func TestParseBadTetromino(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{"trailing space", "#... \n#...\n#...\n#...\n"},
		{"line too short", "#..\n#...\n#...\n#...\n"},
		{"line too long", "#....\n#...\n#...\n#...\n"},
		{"windows line ending", "#...\r\n#...\r\n#...\r\n#...\r\n"},
		{"bad character", "#...\n#...\n#...\n#..x\n"},
		{"tab instead of dot", "#...\n#...\n#...\n#\t..\n"},
		{"only 3 '#'", "#...\n#...\n#...\n....\n"},
		{"5 '#'", "#...\n#...\n#...\n##..\n"},
		{"no '#'", "....\n....\n....\n....\n"},
		{"not connected", "#...\n#...\n....\n.##.\n"},
		{"touching only at corners", "#...\n.#..\n..#.\n...#\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse(test.text)
			if !errors.Is(err, ErrTetromino) {
				t.Fatalf("expected ErrTetromino, got %v", err)
			}
		})
	}
}

func TestParseMovesPieceToTopLeft(t *testing.T) {
	pieces, err := Parse("....\n....\n..##\n..##\n")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	cells := pieces[0].Cells
	if cells[0].R != 0 || cells[0].C != 0 {
		t.Fatalf("expected first cell at (0,0), got (%d,%d)", cells[0].R, cells[0].C)
	}
}

func TestParseFileMissing(t *testing.T) {
	_, err := ParseFile("does-not-exist.txt")
	if !errors.Is(err, ErrFormat) {
		t.Fatalf("expected ErrFormat, got %v", err)
	}
}

func TestParseSampleFile(t *testing.T) {
	pieces, err := ParseFile("../../testdata/sample.txt")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(pieces) == 0 {
		t.Fatal("expected some pieces")
	}
}
