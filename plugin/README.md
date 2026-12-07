# replacedrift plugin

This plugin adds the `checking-go-mod-replace-directives` skill to Claude Code. When you ask about a Go module's `replace` or `exclude` directives, a dependency bump that didn't take effect, or a go.mod review, Claude runs the bundled `scripts/run.sh`, which builds the tool from the Go files next to it. It runs `go mod edit -json`, `go list -m -json all` and `go mod graph` read-only, and reports replaces that hold a dependency below the version other modules require, version-specific replaces that no longer apply, and ones that do nothing. It needs Go 1.22 or newer. See the repository README for examples and limits.

Install it with:

    claude plugin marketplace add GillMacedo/replacedrift
    claude plugin install replacedrift@replacedrift-marketplace
