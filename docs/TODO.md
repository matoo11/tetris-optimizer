# TODO

- [x] Parser: tighten validation (e.g., forbid trailing spaces, ensure 4x4 strictly)
- [x] Solver: heuristic ordering — not doing: sorting changes which arrangement is found, so output would no longer match the spec examples
- [x] Solver: add simple pruning (wasted space check + same-shape pieces only try later spots)
- [x] CLI: add `-max` flag to cap search side (note: the spec asks for only one argument; without the flag nothing changes)
- [x] Tests: rotations/mirrors — not needed: pieces must not be turned or flipped
- [x] Tests: golden tests for known tricky packs and error cases (testdata/golden, update with `go test ./internal/app -update`)
- [x] Perf: DLX — not doing: it picks pieces out of file order, so output would no longer match the spec (a "remaining shapes still fit" check was tried too and gave no speedup)
- [x] Docs: write README with problem statement and examples
