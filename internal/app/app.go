package app

import (
	"flag"
	"fmt"
	"io"
	"os"

	"tetris/internal/parser"
	"tetris/internal/solver"
)

func Main(args []string) {
	Run(args, os.Stdout)
}

// Run handles "tsquare [-max N] file.txt" and prints the square, or ERROR.
func Run(args []string, out io.Writer) {
	flags := flag.NewFlagSet("tsquare", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	maxSize := flags.Int("max", 0, "biggest square side to try (0 means no limit)")

	if len(args) == 0 || flags.Parse(args[1:]) != nil || flags.NArg() != 1 || *maxSize < 0 {
		fmt.Fprintln(out, "ERROR")
		return
	}

	pieces, err := parser.ParseFile(flags.Arg(0))
	if err != nil {
		fmt.Fprintln(out, "ERROR")
		return
	}
	for i := range pieces {
		pieces[i].Label = rune('A' + i)
	}

	grid, err := solver.Solve(pieces, *maxSize)
	if err != nil {
		fmt.Fprintln(out, "ERROR")
		return
	}
	for _, row := range grid {
		fmt.Fprintln(out, string(row))
	}
}
