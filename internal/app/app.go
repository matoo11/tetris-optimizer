package app

import (
	"fmt"
	"os"

	"tetris/internal/parser"
	"tetris/internal/solver"
)

// Main wires CLI -> parse -> solve -> print.
// It prints "ERROR" (and exits 0) on any invalid input per spec.
func Main(args []string) {
	if len(args) != 2 {
		fmt.Println("ERROR")
		return
	}
	path := args[1]
	pieces, err := parser.ParseFile(path)
	if err != nil || len(pieces) == 0 {
		fmt.Println("ERROR")
		return
	}
	// Assign labels A, B, C, ...
	for i := range pieces {
		pieces[i].Label = rune('A' + i)
		// guard overflow beyond 'Z'
		if pieces[i].Label > 'Z' {
			// still valid, continue with ASCII beyond 'Z'
		}
	}
	grid, err := solver.Solve(pieces)
	if err != nil {
		// If no arrangement found up to search bound, spec says leave spaces if not a perfect square.
		// Our solver already allows holes; if still no solution, print ERROR.
		fmt.Println("ERROR")
		return
	}
	for r := 0; r < len(grid); r++ {
		fmt.Println(string(grid[r]))
	}
	_ = os.Stdout.Sync()
}
