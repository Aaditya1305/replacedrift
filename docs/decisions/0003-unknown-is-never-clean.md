# 3. Input that can't be trusted gets no result

Status: accepted, 2026-12-07

A failed go command, an empty or cut-off output, or outputs from different runs could make a held-back replace look fine. In all of these cases the tool exits 3 and prints why, with or without `-fail`, and never prints "No replace is held back". A cut at a line end of `go mod graph` can't be seen in its content, so snapshots carry a SHA-256 manifest, and `-load` refuses files that don't match it or snapshots without one.
