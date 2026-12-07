# Security

Report vulnerabilities through [GitHub's private vulnerability reporting](https://github.com/GillMacedo/replacedrift/security/advisories/new), not in a public issue.

`replacedrift` runs only `go mod edit -json`, `go list -m -json all` and `go mod graph`, read-only, and never runs code from the modules it checks. Please report privately if a crafted go.mod or snapshot could make it do anything else. A wrong or missed finding is a normal bug, unless it makes a module look clean when a replace holds back a dependency. If it does, report it privately too.
