# Architecture

    module dir --> go mod edit -json      (directives as the go command parses them)
               --> go list -m -json all   (selected version of each module, and the replacement applied)
               --> go mod graph           (who requires what)
               (or -load: the same three files plus snapshot.json with their SHA-256)
          --> parseSnapshot --> problems, or a snapshot the three outputs agree on
          --> analyze --> one finding per replace and exclude, problems first

- **Why the go command.** Minimal version selection, graph pruning, version-specific replaces and excludes are all applied by the go command. Reading its output means the tool reports what the build does, not a reimplementation of it. The tool only compares versions, with `semver.go`.
- **Read-only.** `GOFLAGS=-mod=readonly` makes the go command fail rather than edit go.mod or go.sum. `GOWORK=off` reads the module on its own. Both replace whatever the user set.
- **Selected and builds.** In `go list -m -json all`, `Version` is the version selection picked and `Replace` is what the build uses instead. A held-back replace is one where `Replace` is the same path at a lower version.
- **Requirers.** `go mod graph` lists requirements of every module version in the pruned graph. Only edges from the main module and from the selected version of each module count, since other versions aren't built.
- **Trust.** Each output must be non-empty text and parse. Then they must agree: one main module, the same in all three; every selected module is the target of a graph edge; every path in the graph is in the list at a version at least as high as any edge asks; every require line is in the list at a version at least as high; every replace that should apply shows up as the `Replace` of its module. A list cut between two JSON objects fails these checks. A graph cut at a line end can't be detected from its content, because `go mod graph` prints in traversal order, so `-load` only accepts snapshots whose files match the SHA-256 sums `-save` wrote.
- **Exit codes.** 0 done, 1 with `-fail` when a held-back or not-applied replace is found, 2 usage, 3 any input that can't be trusted. With `-r`, one untrusted module makes the run exit 3.

Key choices are in `decisions/`.
