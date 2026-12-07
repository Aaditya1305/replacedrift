# Changelog

All notable changes are documented here, in [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format. This project uses [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - 2026-12-07
### Added
- Checks each `replace` and `exclude` directive in go.mod against `go list -m -json all` and `go mod graph`, run read-only with `GOWORK=off` and `-mod=readonly`
- Reports held-back replaces with every module that requires a newer version, version-specific replaces that no longer apply, and unused replaces and excludes
- Notes for pinned, ahead, fork, local and `+incompatible` replacements, and for excludes that change the selected version
- `-r` checks every module in a repository, skipping `vendor`, `testdata` and hidden folders
- `-save` and `-load` snapshots with a SHA-256 manifest, so a cut or edited snapshot is refused
- Exit code 3 for input that can't be trusted: a failed go command, empty, binary or cut-off output, or outputs that disagree
- `-fail` and `-json` options, and go.mod line numbers for each finding
- Claude Code plugin with the `checking-go-mod-replace-directives` skill
