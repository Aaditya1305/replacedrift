# 4. Fork and +incompatible replacements are notes

Status: accepted, 2026-12-07

On rancher, the graph selects `k8s.io/client-go v12.0.0+incompatible`, an old tag from before client-go had a go.mod, and go.mod replaces it with v0.37.3. Semver ranks v12 higher, so a plain comparison called this held back, which is false. Versions of different module paths can't be compared either. Both cases are reported as notes that ask the user to check dates or commits, and never count for `-fail`.
