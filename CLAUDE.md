# replacedrift

Claude Code skill and Go CLI that checks the replace and exclude directives in a Go module's go.mod against the module graph the go command builds.

## Architecture
`plugin/scripts/` holds the tool, standard library only, built by `run.sh` or `go run ./plugin/scripts`. `gocmd.go` runs `go mod edit -json`, `go list -m -json all` and `go mod graph` read-only, and saves or loads snapshots with a SHA-256 manifest. `snapshot.go` parses the three outputs and cross-checks them, recording every reason the input can't be trusted. `analyze.go` turns each directive into one finding. `semver.go` compares versions as the go command does. `main.go` has flags, exit codes and text output. `plugin/skills/checking-go-mod-replace-directives/SKILL.md` tells Claude how to use it. See `docs/architecture.md`.

## Commands
- `make test`: gofmt, vet, unit tests and integration tests in `tests/` (offline, through a file-based GOPROXY)
- `make lint`: plugin and marketplace validation
- `make demo`: run on the saved snapshots

## Conventions
- Standard library only. The tool itself never uses the network. The go commands it runs may, through the user's GOPROXY.
- Never edit go.mod or go.sum: go commands run with `GOFLAGS=-mod=readonly` and `GOWORK=off`.
- Unknown is never clean: a failed go command, an empty, binary or cut-off output, outputs that disagree, or a snapshot that doesn't match its manifest exits 3 with no result. Every new input needs tests for these cases.
- Snapshots in `examples/snapshots/` are real go command output made with `-save`. Don't edit them by hand; their SHA-256 sums are checked. Say in `examples/README.md` where each came from.
- Exit codes are part of the interface: 0, 1 with `-fail`, 2 usage, 3 untrusted.

## Do and don't
- Do say what the build does with a directive, from the go command's own output.
- Don't call a pin wrong. Many are on purpose; say what changed and let the user judge.

## Definition of done
`make test` and `make lint` pass, and `ROADMAP.md`, `CHANGELOG.md` and docs are updated when relevant.
