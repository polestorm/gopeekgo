# 0007 Version 0.2.0, Go 1.26

Status: accepted · 2026-12-12 (owner's request)

## Context

gomermaidgo v0.2.0 draws all 33 Mermaid diagram types and fixes the layout of graphs, and it requires Go 1.26, as every
repository of the family now does. Since v0.1.0 the preview also handles Mermaid and source files (ADR 0006).

## Decision

1. The next version is 0.2.0, with gomermaidgo v0.2.0.
2. `go.mod` says `go 1.26` and older versions of Go are not supported; CI tests 1.26 and the latest. Version 0.1.0 stays
   available for Go 1.22.
3. The release tag is signed, like those of the other public repositories; `v0.1.0` stays as it is.
4. The comparison is measured again with `tools/bench`, because the code and a library changed.

## Consequences

- Building the application needs Go 1.26.
