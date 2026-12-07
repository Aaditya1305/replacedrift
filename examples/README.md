# Examples

## Made-up modules
- `modules/` holds the source of `example.com/lib` v1.2.0 and v1.5.0 and `example.com/b` v1.0.0. The integration tests serve them through a file-based `GOPROXY`. lib v1.2.0 truncates cents, v1.5.0 rounds them, and b requires v1.5.0.
- `shop/` requires b and lib v1.5.0 but has a replace that pins lib to v1.2.0, a version-specific replace for b v0.9.0, and a replace of a module it doesn't use. Built, it prints `lib v1.2.0, total of 0.29 and 0.57: 84 cents`.
- `shop-fixed/` is the same program without the replaces. It prints `86 cents`.

## Snapshots
Each folder in `snapshots/` was made with `replacedrift -save` and holds the real output of `go mod edit -json`, `go list -m -json all` and `go mod graph`, a copy of go.mod as `go.mod.txt` (so tools don't take it for a module), and `snapshot.json` with their SHA-256 sums. Paths in `list.json` point at the module cache of the machine that made them.

| Snapshot | Source | Commit | License |
|---|---|---|---|
| `shop` | `examples/shop`, through the file-based proxy | this repo | MIT |
| `shop-cut` | `shop` with the last line of `graph.txt` removed after saving, to show that `-load` refuses it | this repo | MIT |
| `cortex` | github.com/cortexproject/cortex, default branch | 0257a919a891478782e473acfef7daaea4cccd01 (2026-12-07) | Apache-2.0 |
| `thanos` | github.com/thanos-io/thanos, default branch | a260a9bb741ef9c01e25be085fc6813cce99f3a4 (2026-11-26) | Apache-2.0 |
| `cilium` | github.com/cilium/cilium, default branch | fd257038b46d024c7b860f85816b693feab290db (2026-12-07) | Apache-2.0 |
| `rancher` | github.com/rancher/rancher, default branch | 619bd4850d9278f7d11847bf3d6d6a16dc5c1a83 (2026-12-07) | Apache-2.0 |

The project snapshots were made with Go 1.27.4 on Linux arm64, with go.mod files downloaded from proxy.golang.org. They hold module paths and versions from each project's go.mod and module graph, and no source code.
