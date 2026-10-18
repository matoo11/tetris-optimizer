package solver

import (
	"strings"
	"testing"

	"tetris/internal/parser"
)

func solveText(t *testing.T, text string) string {
	t.Helper()
	pieces, err := parser.Parse(text)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	for i := range pieces {
		pieces[i].Label = rune('A' + i)
	}
	grid, err := Solve(pieces, 0)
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
	got := solveText(t, "####\n....\n....\n....\n")
	want := "AAAA\n....\n....\n...."
	if got != want {
		t.Fatalf("wrong result\ngot:\n%s\n\nwant:\n%s", got, want)
	}
}

func TestSolveNoPieces(t *testing.T) {
	if _, err := Solve(nil, 0); err != ErrNoPieces {
		t.Fatalf("expected ErrNoPieces, got %v", err)
	}
}

func TestWastedCells(t *testing.T) {
	b := newBoard(4)
	//   .AAA
	//   A...
	//   A...
	//   A...
	for i := 1; i < 4; i++ {
		b.cells[0][i] = 'A'
		b.cells[i][0] = 'A'
	}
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

func TestSolveMaxSize(t *testing.T) {
	pieces, err := parser.Parse("####\n....\n....\n....\n")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	pieces[0].Label = 'A'
	if _, err := Solve(pieces, 3); err != ErrTooBig {
		t.Fatalf("max 3: expected ErrTooBig, got %v", err)
	}
	if _, err := Solve(pieces, 4); err != nil {
		t.Fatalf("max 4: expected no error, got %v", err)
	}
}
