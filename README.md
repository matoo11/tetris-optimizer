# tetris-optimizer

A Go program that reads a list of tetrominoes from a text file and puts them
together into the smallest square possible.

## The problem

- The program gets one argument: the path to a text file of tetrominoes.
- It must fit all the pieces into the smallest square it can.
- Each piece is printed with a capital letter: `A` for the first piece in the
  file, `B` for the second, and so on.
- Pieces keep the shape they have in the file. They are never turned or flipped.
- If the pieces can't fill the square completely, the empty cells are shown as `.`.
- If the file or any piece is badly formatted, the program prints `ERROR`.

Only the Go standard library is used.

## Usage

```
go run ./cmd/tsquare <file>
go run ./cmd/tsquare -max <N> <file>
```

`-max N` stops trying once the square gets bigger than N×N, and prints `ERROR`
if the pieces did not fit by then. Without it, there is no limit.

## File format

- Each piece is 4 lines of exactly 4 characters, using only `#` and `.`.
- Each piece has exactly 4 `#`, and they must touch each other by their sides
  (touching only at a corner does not count).
- Pieces are separated by exactly one empty line.
- The file may end with one empty line after the last piece, but not more.
- No spaces anywhere, and no Windows line endings (`\r\n`).

A piece can be drawn anywhere inside its 4×4 block.

## Examples

A line and a square that can't fill a 3×3, so they need a 4×4 with empty cells:

```
$ cat example.txt
#...
#...
#...
#...

....
....
..##
..##
$ go run ./cmd/tsquare example.txt
ABB.
ABB.
A...
A...
```

The sample from the subject ([testdata/sample.txt](testdata/sample.txt)):

```
$ go run ./cmd/tsquare testdata/sample.txt
ABBBB.
ACCCEE
AFFCEE
A.FFGG
HHHDDG
.HDD.G
```

A bad file:

```
$ printf '#...\n#...\n#...\n#... \n' > bad.txt
$ go run ./cmd/tsquare bad.txt
ERROR
```

## How it works

1. **Parse** ([internal/parser](internal/parser)): read the file, check every
   rule above, and move each piece to the top left of its block.
2. **Solve** ([internal/solver](internal/solver)): start with the smallest square
   that has room for 4 cells per piece. Place the pieces in file order, each one
   as high and as far left as it fits. If a piece fits nowhere, go back and move
   the piece before it. If nothing works, try a square one size bigger.
3. **Print** ([internal/app](internal/app)): print the square, or `ERROR`.

Two checks skip tries that can never work, without changing the answer:

- **Wasted space:** an empty area of k cells can only hold whole pieces, so k % 4
  of its cells are always lost. If more cells are lost than the square can
  spare, that try stops.
- **Same shapes:** two pieces with the same shape can swap places and give the
  same picture, so the second one only tries spots after the first.

Because pieces are always placed in file order, the output matches the
examples in the subject. Sorting the pieces or using DLX (Algorithm X) would be
faster on big inputs, but they find a different arrangement, so they are not
used.

## Speed

Most inputs with up to 10 pieces finish right away. Some mixes of 12 or more
pieces can take several seconds.

## Tests

```
go test ./...
```

- [internal/parser](internal/parser) and [internal/solver](internal/solver)
  have unit tests.
- [testdata/golden](testdata/golden) has the example files from the subject:
  each `NAME.txt` is an input and `NAME.golden` is its exact expected output.
  Files starting with `bad` must print `ERROR`. For the others, the test also
  checks that every letter has the right shape.

After changing the output on purpose, rewrite the golden files and check the diff:

```
go test ./internal/app -update
git diff testdata/golden
```

## Project layout

```
cmd/tsquare/      main package
internal/app/     command line: flags, reading, printing
internal/parser/  reading and checking the file
internal/solver/  finding the smallest square
internal/model/   Point and Piece types
testdata/         sample file and golden test cases
docs/TODO.md      work list
```
