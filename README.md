[![Go Reference](https://pkg.go.dev/badge/github.com/PithomLabs/talang.svg)](https://pkg.go.dev/github.com/PithomLabs/talang)

# Talang (PithomLabs fork)

Talang is a small Lisp-dialect expression language implemented in Go. This
fork keeps the original interpreter and adds a **safe evaluation profile**
(`safe` package): a fixed predicate-only function set, mandatory resource
bounds, strict types with explicit missing/null semantics, and structured,
reproducible evaluation evidence.

> **Attribution:** this project is a fork of
> [talon-one/talang](https://github.com/talon-one/talang) (fork point
> `38ca351`). The original project, its copyright, and its MIT license are
> preserved; see [License](#license). Upstream documentation below that no
> longer applies to this fork is marked as such.

- [Install](#install)
- [Quick start (safe evaluator)](#quick-start-safe-evaluator)
- [Safe profile](#safe-profile)
- [Legacy interpreter](#legacy-interpreter)
- [CLI](#cli)
- [Development](#development)
- [Repository layout](#repository-layout)
- [License](#license)

## Install

Requires Go 1.27.3 or later.

```sh
go get github.com/PithomLabs/talang@v0.1.0
```

## Quick start (safe evaluator)

```go
import (
    "context"

    "github.com/PithomLabs/talang/safe"
    "github.com/PithomLabs/talang/token"
)

ev, err := safe.NewEvaluator(safe.DefaultConfig())
if err != nil {
    panic(err)
}
snapshot := token.NewMap(map[string]*token.TaToken{
    "vendor": token.NewMap(map[string]*token.TaToken{
        "tier": token.NewString("gold"),
    }),
})
res, err := ev.Evaluate(context.Background(), `(= (. vendor tier) "gold")`, snapshot)
if err != nil {
    panic(err) // typed error; res still carries failure evidence
}
fmt.Println(res.Decision) // true
fmt.Println(res.Digest)   // semantic digest (no timestamps)
```

The evaluator takes only an expression and an immutable input snapshot. It
performs no I/O and reaches no network, database, filesystem, or host
callback.

## Safe profile

**Decisions.** Every evaluation ends in `true`, `false`, or
`indeterminate`. Missing data yields `indeterminate` with a reason, never a
silent `false`; an explicit null stays distinct from missing. Type
mismatches are errors, never `false`.

**Fixed function set (38 names, version `1`).** No templates, mutation,
user lambdas, higher-order evaluation, wall-clock reads, or domain
functions. Anything outside this set fails with `rule.unknown_function`:

| Group | Functions |
|---|---|
| Logic | `and`, `or`, `not` |
| Equality | `=`, `!=` |
| Lookup | `.` (path resolver) |
| Order | `>`, `<`, `>=`, `<=` |
| Arithmetic | `+`, `-`, `*`, `/`, `mod` (guarded; division by zero is an error) |
| Collection | `count`, `min`, `max`, `head`, `tail`, `item` |
| String | `contains`, `startswith`, `endswith`, `concat` |
| Time | `before`, `after`, `betweentimes`, `parsetime`, `formattime`, `year`, `month`, `day`, `hour`, `minute` |
| Presence | `exists`, `isEmpty`, `sum` |

**Mandatory bounds** (`safe.DefaultConfig`): source 16,384 bytes, depth 64,
nodes 50,000, steps 200,000, strings 65,536 bytes, output 65,536 bytes,
plus context cancellation. Exhaustion returns a typed `limit.*` error,
never a panic or a partial decision.

**Evidence.** Each result carries the decision, the canonical top-level
value, a step-by-step explanation trace (`Matched`), a structured error
when one occurred, a semantic digest, and the evaluator (`1`) and
function-set (`1`) versions. Digests cover semantic output only, so
identical rules and snapshots reproduce byte-identical evidence.
Expressions digest canonically too (`token.Digest` over the lexed AST):
reformatting never forks identity.

**Error codes.** `rule.parse`, `rule.unknown_function`, `rule.type`,
`rule.result_type`, `rule.eval`, `snapshot.invalid`, `limit.source`,
`limit.depth`, `limit.nodes`, `limit.steps`, `limit.output`,
`limit.cancelled`. Errors are failures, not a fourth decision.

## Legacy interpreter

The original Talon.One interpreter is preserved unchanged in behavior:
`talang.MustNewInterpreter()` with `LexAndEvaluate`, templates, `set`,
user functions, and the full historical core library. It carries no safety
profile: treat it as a compatibility API, and prefer `safe` for evaluating
untrusted input. The historical function reference lives in
[`docs/functions.md`](docs/functions.md); the upstream playground and docs
site referenced there belong to Talon.One, not this fork.

## CLI

The interactive CLI/playground is a separate module so CLI dependencies
never enter the library build:

```sh
task cli:build
cd cmd/talang-cli && go run . --help
```

## Development

Every routine operation runs through the Taskfile:

| Task | Purpose |
|---|---|
| `task check` | gofmt check, `go vet`, build |
| `task test` | Full test suite, once |
| `task race` | Full suite with the race detector |
| `task fuzz` | `FuzzEvaluate` seed corpus plus a timed run |
| `task lint` | Static checks (gofmt clean, vet) |
| `task cli:build` | Build the separate CLI module |
| `task release:verify` | Pre-release gate: `check` + `race` + library-graph check + clean-tree check. Creates no tag and pushes nothing. |

The legacy Makefile remains for reference but is not required.

## Repository layout

| Path | Contents |
|---|---|
| `safe/` | Safe evaluation profile (the v0.1.0 deliverable) |
| `token/` | Token model, canonical JSON, digests, `Missing` values |
| `lexer/`, `interpreter/`, `corefn/` | Preserved upstream engine |
| `cmd/talang-cli/` | Separate CLI/playground module |
| `examples/`, `docs/` | Preserved upstream examples and function reference |
| `testhelpers/` | Shared test helpers |

## License

Talang is released under the [MIT License](LICENSE).

Copyright 2018 Talon.One GmbH (upstream project
[talon-one/talang](https://github.com/talon-one/talang), from which this
fork derives). The upstream copyright and permission notices are preserved
verbatim in [LICENSE](LICENSE).
