# TODO

- [ ] Parser: tighten validation (e.g., forbid trailing spaces, ensure 4x4 strictly)
- [ ] Solver: add heuristic ordering (e.g., sort pieces by bounding-box area / branching factor)
- [ ] Solver: add simple pruning (row/col occupancy bitsets)
- [ ] CLI: add `-max` flag to cap search side for very large inputs
- [ ] Tests: property tests for rotations/mirrors producing unique orientations
- [ ] Tests: golden tests for known tricky packs and error cases
- [ ] Perf: implement DLX (Algorithm X) for exact cover (optional enhancement)
- [ ] Docs: write README with problem statement and examples
