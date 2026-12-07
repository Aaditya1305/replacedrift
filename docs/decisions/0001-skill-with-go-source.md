# 1. A skill with Go source, not an MCP server

Status: accepted, 2026-12-07

The check needs the go command, which anyone using it has. A skill that builds a small standard-library Go program with `run.sh` needs nothing else, and the same program works as a CLI in CI. An MCP server would add a Node package and a long-running process for a check that runs once per question.
