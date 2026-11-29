# Repository Guidelines

## Project Structure & Module Organization
- Root module `github.com/mikeschinkel/go-dt` holds core domain types (paths, URLs, identifiers) alongside helpers; see `*.go` in the repo root.
- `test/` exercises end-to-end behavior and houses fuzz corpus tests; each submodule with a `/test` folder mirrors this pattern.
- Optional submodules: `appinfo/`, `dtglob/`, and `dtx/` contain auxiliary packages; each may have its own `go.mod` and tests.
- `examples/` contains small binaries; `bin/` (created by builds) is disposable.
- `adrs/` documents architectural decisions; consult when proposing API changes.

## Build, Test, and Development Commands
- `just work` — write the (uncommitted) `go.work` over every module; run once before local development. CI uses `GOWORK=off`.
- `just test` — run race-enabled unit tests for root and all submodules; writes `coverage.txt`.
- `just test-corpus` — execute fuzz corpus regressions via `TestFuzzCorpus` in each module.
- `just lint` — run golangci-lint (v2.15.0) across modules.
- `just fmt` / `just vet` — gofmt all files; go vet.
- `just build` — compile packages; `just examples` builds each example into `./bin/`, then runs each example module's tests, which run the example and check its output.
- `just ci` — convenience recipe that runs fmt, vet, lint, and full test suite locally.

## Coding Style & Naming Conventions
- Go 1.27 expected; keep modules tidy with `just tidy`; publishable modules (`dtx`, `appinfo`, `dtglob`) require a published go-dt and carry no `replace`.
- Always `gofmt`; prefer small, composable methods on domain types (DirPath, Filepath, URL) over package functions.
- Exported types and methods use PascalCase; keep package-level names minimal and consistent with existing DT vocabulary.
- Use `context.Context` as the first arg when applicable; avoid stutter (`dt.DirPath`, not `dt.PathDirPath`).

## Testing Guidelines
- Tests live in `test/` modules, not in `*_test.go` files beside the code (Endless decision ED-1650). The root `test/` module tests the root package's exported API; each nested module tests through `<module>/test/`. An unexported function that genuinely needs a test gets an exported wrapper in a build-tagged file, never an in-package test, so test dependencies stay out of the library's `go.mod`.
- Include race detection and coverage locally (`just test`); keep fuzz corpora current when adding fuzzers.
- Prefer table-driven tests; use temporary dirs via helpers in `dtx` when available.

## Commit & Pull Request Guidelines
- Follow the existing Conventional Commit style seen in history (`feat:`, `fix:`, `chore:`); scope names optional but encouraged for modules.
- PRs should explain motivation, summarize behavioral changes, and list validation (`just test`, `just lint`, etc.).
- Link related issues/ADRs and include repro steps or logs when fixing bugs; screenshots only when UI output is relevant (rare here).
- Keep changes focused; cross-module edits should note downstream impact on domain types and semantics.

<!-- endless (managed by `endless project init`) -->
## Endless

This project's work is tracked with Endless. Run `endless guide` before
starting work.
