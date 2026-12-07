# 2. Ask the go command what the build selects

Status: accepted, 2026-12-07

Parsing go.mod and redoing minimal version selection would need every dependency's go.mod, graph pruning rules and the precedence of version-specific replaces, and any difference from the go command would produce wrong findings. `go list -m -json all` already reports the selected version and the replacement applied, and `go mod graph` the requirements. The tool only compares their answers. The cost is that `go list` needs the go.mod files of all dependencies, from the module cache or the proxy.
