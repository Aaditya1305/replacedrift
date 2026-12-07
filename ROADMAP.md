# Roadmap

## Next
- Check the replace directives in a `go.work` file against the workspace's module graph
- A Markdown output for pull request comments, with only the directives a go.mod change touched
- Show the date of both tags for `+incompatible` and fork findings, from the module proxy's `.info` files

## Later
- Compare two snapshots, to show which directives became held back or unused between two commits
- Read `retract` directives of the replacement version, so a replace to a retracted version is reported
