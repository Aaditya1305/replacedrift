---
name: checking-go-mod-replace-directives
description: Checks the replace and exclude directives in a Go module's go.mod against the module graph the go command builds, and finds replaces that hold a dependency below the version other modules require, version-specific replaces that no longer apply, and replaces or excludes that do nothing. Use when the user reviews a go.mod change, asks why a Dependabot or Renovate bump of a Go dependency had no effect, cleans up old replace directives, or wonders whether a replace still matters.
---

# Checking go.mod replace directives

A `replace` in go.mod wins over every `require` in the module graph, and Go prints no warning when it does. A replace pinned during an old incident keeps the old code after a dependency starts to need a newer version, and after Dependabot raises the require line. A replace that names one version (`replace M v1.2.0 => ...`) silently stops applying once M is upgraded. The bundled tool compares each directive with what the go command really selects.

## Run the tool

From the module directory, or with the directory as an argument:

    sh "${CLAUDE_PLUGIN_ROOT}/scripts/run.sh" path/to/module

It runs `go mod edit -json`, `go list -m -json all` and `go mod graph` with `GOWORK=off` and `-mod=readonly`, so it never edits go.mod or go.sum. `go list` may download go.mod files of dependencies through the user's GOPROXY. For a repository with several modules, add `-r` and pass the root. Add `-json` for structured output.

Exit codes: 0 done, 1 with `-fail` when a replace is held back or not applied, 2 bad usage, 3 the module or snapshot can't be trusted. With exit 3, show the user the go command's error (a go.mod that doesn't parse, a missing go.sum entry, no network for go.mod downloads) and stop. Never report a clean result from an exit 3 run.

## Read the result

- `HELD-BACK`: the build uses an older version than the graph selects. The tool lists each module that requires a newer one. If only the module's own require line asks for it, an update tool probably raised it and the replace undid it.
- `NOT-APPLIED`: a version-specific replace no longer matches the selected version, so whatever it carried (a fork, a security fix) is gone from the build.
- `UNUSED`, `EXCLUDE-UNUSED`: the directive does nothing today.
- `PINNED`, `AHEAD`, `FORK`, `LOCAL`, `INCOMPATIBLE`, `EXCLUDE-ACTIVE`: notes. A fork or a `+incompatible` tag can't be ranked by version, so check the dates or commits yourself.

## Then

1. For each held-back replace, find why it was added: `git log -L` on the go.mod line, or `git log -S 'replace MODULE'`. Read the commit message and any linked issue.
2. Say what removing or raising it would change. Suggest the smallest edit, such as removing the replace, or raising the replacement to the selected version. To check an edit, make it in a copy of go.mod and run `go build ./... && go test ./...`.
3. For a not-applied replace, say whether it should now name the selected version or be removed.

## Don't

- Don't edit go.mod or go.sum, or run `go get` or `go mod tidy`, unless the user asks.
- Don't say a dependency is safe because no replace holds it back. This tool checks directives only, not vulnerabilities or API changes.
- Don't treat a `go.work` file's replaces as checked. The tool reads each module on its own.
