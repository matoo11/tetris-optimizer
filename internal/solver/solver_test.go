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
