Add this check for replace or exclude directives: $ARGUMENTS

1. Reproduce the case with the real go command first: add made-up modules under `examples/modules/PATH@VERSION/` and a module that uses them, and confirm with `go list -m -json all` what the build really selects.
2. Add the kind to `plugin/scripts/analyze.go`, with a message that says what the build does, not what it might do. Decide whether it is a problem (counts for `-fail`) or a note.
3. Add an integration test in `tests/` that runs the go command on the example, and a unit test in `plugin/scripts`.
4. Add the kind to the README table and to `CHANGELOG.md`, then run `make test`.
