package solver

import (
	"strings"
	"testing"

	"tetris/internal/parser"
)

// solveText parses the text, gives letters to the pieces and solves.
func solveText(t *testing.T, text string) string {
	t.Helper()
	pieces, err := parser.Parse(text)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	for i := range pieces {
		pieces[i].Label = rune('A' + i)
	}
	grid, err := Solve(pieces)
	if err != nil {
		t.Fatalf("solve failed: %v", err)
	}
	var lines []string
	for _, row := range grid {
		lines = append(lines, string(row))
	}
	return strings.Join(lines, "\n")
}

func TestSolveExamples(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{
			name: "one square",
			text: "....\n.##.\n.##.\n....\n",
			want: "AA\nAA",
		},
		{
			name: "line and square leave spaces",
			text: "#...\n#...\n#...\n#...\n\n....\n....\n..##\n..##\n",
			want: "ABB.\nABB.\nA...\nA...",
		},
		{
			name: "sample from the spec",
			text: "...#\n...#\n...#\n...#\n\n" +
				"....\n....\n....\n####\n\n" +
				".###\n...#\n....\n....\n\n" +
				"....\n..##\n.##.\n....\n\n" +
				"....\n.##.\n.##.\n....\n\n" +
				"....\n....\n##..\n.##.\n\n" +
				"##..\n.#..\n.#..\n....\n\n" +
				"....\n###.\n.#..\n....\n",
			want: "ABBBB.\nACCCEE\nAFFCEE\nA.FFGG\nHHHDDG\n.HDD.G",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := solveText(t, test.text)
			if got != test.want {
				t.Fatalf("wrong result\ngot:\n%s\n\nwant:\n%s", got, test.want)
			}
		})
	}
}

func TestSolvePiecesKeepTheirShape(t *testing.T) {
	// A flat line can not be turned, so it needs a 4x4 square.
	got := solveText(t, "####\n....\n....\n....\n")
	want := "AAAA\n....\n....\n...."
	if got != want {
		t.Fatalf("wrong result\ngot:\n%s\n\nwant:\n%s", got, want)
	}
}

func TestSolveNoPieces(t *testing.T) {
	if _, err := Solve(nil); err != ErrNoPieces {
		t.Fatalf("expected ErrNoPieces, got %v", err)
	}
}

func TestWastedCells(t *testing.T) {
	b := newBoard(4)
	// Fill the first column and the top row except one corner cell.
	//   .AAA
	//   A...
	//   A...
	//   A...
	for i := 1; i < 4; i++ {
		b.cells[0][i] = 'A'
		b.cells[i][0] = 'A'
	}
	// The corner cell is alone (1 lost), the 3x3 area has 9 cells (1 lost).
	if got := b.wastedCells(); got != 2 {
		t.Fatalf("expected 2 wasted cells, got %d", got)
	}
}

func TestFindTwins(t *testing.T) {
	text := "##..\n##..\n....\n....\n\n" +
		"####\n....\n....\n....\n\n" +
		"....\n.##.\n.##.\n....\n"
	pieces, err := parser.Parse(text)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	got := findTwins(pieces)
	want := []int{-1, -1, 0}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, got)
		}
	}
}
