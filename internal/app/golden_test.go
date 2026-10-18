package app

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tetris/internal/model"
	"tetris/internal/parser"
)

var update = flag.Bool("update", false, "rewrite the .golden files with the current output")

// Each testdata/golden/NAME.txt is run and compared with NAME.golden.
func TestGolden(t *testing.T) {
	inputs, err := filepath.Glob("../../testdata/golden/*.txt")
	if err != nil || len(inputs) == 0 {
		t.Fatal("no golden test files found")
	}
	for _, input := range inputs {
		name := strings.TrimSuffix(filepath.Base(input), ".txt")
		goldenPath := strings.TrimSuffix(input, ".txt") + ".golden"

		t.Run(name, func(t *testing.T) {
			got := run(input)
			if *update {
				if err := os.WriteFile(goldenPath, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("missing %s, run: go test ./internal/app -update", goldenPath)
			}
			if got != string(want) {
				t.Fatalf("wrong output\ngot:\n%s\nwant:\n%s", got, want)
			}

			isBad := strings.HasPrefix(name, "bad_")
			if isBad && got != "ERROR\n" {
				t.Fatalf("bad file should print ERROR, got:\n%s", got)
			}
			if !isBad {
				checkAnswer(t, input, got)
			}
		})
	}
}

// checkAnswer makes sure the square really holds every piece with its own shape.
func checkAnswer(t *testing.T, input, answer string) {
	t.Helper()
	pieces, err := parser.ParseFile(input)
	if err != nil {
		t.Fatalf("input should be good: %v", err)
	}
	rows := strings.Split(strings.TrimSuffix(answer, "\n"), "\n")
	size := len(rows)
	if size*size < 4*len(pieces) {
		t.Fatalf("a %dx%d square is too small for %d pieces", size, size, len(pieces))
	}

	found := map[rune][]model.Point{}
	for row, line := range rows {
		if len(line) != size {
			t.Fatalf("line %d has %d characters, the square is %d wide", row+1, len(line), size)
		}
		for col, letter := range line {
			if letter != '.' {
				found[letter] = append(found[letter], model.Point{R: row, C: col})
			}
		}
	}
	if len(found) != len(pieces) {
		t.Fatalf("expected %d letters, found %d", len(pieces), len(found))
	}
	for i, piece := range pieces {
		letter := rune('A' + i)
		cells := model.Normalize(found[letter])
		if len(cells) != len(piece.Cells) {
			t.Fatalf("letter %c has %d cells, expected 4", letter, len(cells))
		}
		for j := range cells {
			if cells[j] != piece.Cells[j] {
				t.Fatalf("letter %c does not have the shape of piece %d", letter, i+1)
			}
		}
	}
}
