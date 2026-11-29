Mike, 2026-11-29: "We need to build examples and have at least minimal tests for them so that the user trying them does not get a bad experience."

How things are today: each example module (examples/basic_usage, examples/hook_adapters) builds against root through `replace github.com/mikeschinkel/go-dt => ../..`. The examples are built only by `just examples` (part of `just ensure-valid`) and by the Release workflow for a root release; nothing runs them, so "works" means only "compiles".

CI: gomion's generated Test workflow, which go-dt adopts in E-2471, builds the examples but does not run their tests. Running them in CI is gomion E-2695, a template change, since the generated files must not be hand-edited.

Scope history: this task was filed by Endless E-2445 for just recipes that call endless-go gomod next-version, floors and release-check. On 2026-11-29 Mike dropped the recipes (option b), because endless project release (Endless E-2689) is the user-facing release command and would make a manual recipe path redundant. Only the examples work remains.
