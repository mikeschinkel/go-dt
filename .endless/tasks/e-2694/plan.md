# Plan: smoke tests for go-dt's example modules

1. In each example module under examples/ (basic_usage, hook_adapters), add main_test.go in package main with `func Example() { main() }` followed by an `// Output:` comment holding the program's exact output. go test's example harness captures stdout and compares it, so the expected output sits beside the call and needs no stdout plumbing. Both examples print deterministic text and touch no network or files.
2. Run `GOWORK=off go test ./...` in each example module; confirm that changing one printed line fails the test, then restore it.
3. In the justfile's `examples` recipe, keep the build into ./bin/ and add `go test ./...` in each example directory, under the recipe's existing `set -euo pipefail` so any failure stops it. Update the recipe's comment. `ensure-valid` already depends on `examples`, so it picks up the tests.
4. Update the `just examples` line in AGENTS.md's command list.
5. Run `just examples` and `just ensure-valid`.
