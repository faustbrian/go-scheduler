# scheduler

[![CI](https://github.com/faustbrian/go-scheduler/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/faustbrian/go-scheduler/actions/workflows/ci.yml)
[![Documentation](https://img.shields.io/badge/docs-adoption_and_API-blue)](docs/index.md)
[![Go Reference](https://pkg.go.dev/badge/github.com/faustbrian/go-scheduler/v4.svg)](https://pkg.go.dev/github.com/faustbrian/go-scheduler/v4)
[![Release](https://img.shields.io/github/v/release/faustbrian/go-scheduler?sort=semver)](https://github.com/faustbrian/go-scheduler/releases)
[![Go](https://img.shields.io/badge/go-1.27.0-00ADD8?logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

`scheduler` is a code-defined application scheduler for Go services running
on Kubernetes. Multiple scheduler replicas coordinate through fenced leases,
while durable business work is dispatched to `queue` workers.

The module follows stable v4 compatibility. It does not claim exactly-once execution: leases reduce
duplicate dispatch, and jobs must remain idempotent.

## Adoption entry points

The root module is `github.com/faustbrian/go-scheduler/v4` (stable).
It requires Go 1.27.0. Pin the published `v4.0.0` root tag
with `go get github.com/faustbrian/go-scheduler/v4@v4.0.0`.
Root subpackages share this module. The PostgreSQL and Valkey backends,
`adapters/idempotency` and `adapters/service` are nested modules with their
own `go get`; see the [v4 migration guide](COMPATIBILITY.md#scheduler-v4-migration).

Start with the [documentation map](docs/index.md) for package selection,
examples, operational constraints, and contributor references.

## Requirements

- Go 1.27.0 or later
- PostgreSQL or Valkey 9 for multi-replica deployments
- `queue` with a durable backend for long-running business work

## Installation

```sh
go get github.com/faustbrian/go-scheduler/v4@v4.0.0
# only for the backends and adapters you use:
go get github.com/faustbrian/go-scheduler/postgres/v4@v4.0.0
go get github.com/faustbrian/go-scheduler/valkey/v4@v4.0.0
go get github.com/faustbrian/go-scheduler/adapters/idempotency/v4@v4.0.0
go get github.com/faustbrian/go-scheduler/adapters/service/v4@v4.0.0
```

The root module carries no database or Valkey driver. Queue, HTTP, CLI, and
telemetry integrations remain explicit imports of the root module; installing
a module does not start workers or register globals.

## Five-minute quickstart

Run the complete process-local example and stop it with `Ctrl-C` after an
occurrence:

```sh
go run github.com/faustbrian/go-scheduler/v4/examples/basic@v4.0.0
```

The production-shaped construction path for a multi-replica service is:

```go
schedule, err := scheduler.NewSchedule(
    "nightly-report",
    "reports.generate",
    scheduler.Daily(),
    scheduler.WithTimezone("Europe/Helsinki"),
    scheduler.WithOneServer(5*time.Minute),
)
if err != nil {
    return err
}

registry, err := scheduler.Compile(schedule)
if err != nil {
    return err
}

dispatcher, err := schedulerqueue.New(durableQueue)
if err != nil {
    return err
}

runner, err := scheduler.NewRunner(
    registry,
    postgresLeases,
    dispatcher,
    scheduler.WithOwner(podName),
)
if err != nil {
    return err
}

return runner.Run(ctx)
```

Compile the immutable registry during startup so invalid expressions, duplicate
names, and unavailable time zones fail before the pod becomes ready. On
shutdown, cancel `Run` and call `Drain` with a deadline.

Laravel-style frequency helpers are available as interval constructors and
recurring constraints are schedule options:

```go
schedule, err := scheduler.NewSchedule(
    "weekday-sync",
    "accounts.sync",
    scheduler.EveryTenMinutes(),
    scheduler.WithWeekdays(),
    scheduler.WithBetween("8:00", "17:00"),
    scheduler.WithTimezone("America/Chicago"),
)
```

Laravel-compatible execution controls compose with those options:

```go
schedule, err := scheduler.NewSchedule(
    "weekday-sync",
    "accounts.sync",
    scheduler.Hourly(),
    scheduler.WithWeekdays(),
    scheduler.WithBetween("8:00", "17:00"),
    scheduler.WithTimezone("America/Chicago"),
    scheduler.WithoutOverlappingFor(10*time.Minute),
    scheduler.OnOneServer(),
    scheduler.RunInBackground(),
)
```

`WithoutOverlappingFor(scheduler.DefaultOverlapTTL)` matches Laravel's
1,440-minute default, while `OnOneServer()` uses an
independent one-hour occurrence lease. The `schedulerlease.Store` supplied to
`NewRunner` is the explicit equivalent of Laravel's `useCache`; all replicas
must receive the same PostgreSQL or Valkey store. Use CLI `clear-cache` only
after isolating any old executor that may still be performing side effects.

Custom cron expressions accept five fields or an optional leading seconds
field. See the [API reference](docs/api.md#frequency-and-constraints) for every
frequency helper and its Laravel mapping.

Applications own pause and resume triggers instead of invoking scheduler
commands. `PauseState` is suitable for one process; multi-replica deployments
should supply a shared persistent implementation of the narrow interfaces:

```go
pause := scheduler.NewPauseState()
runner, err := scheduler.NewRunner(
    registry,
    leases,
    executor,
    scheduler.WithOwner(podName),
    scheduler.WithPauseSource(pause),
)

// An authenticated endpoint, backpressure controller, or application command
// may call these idempotently.
_ = pause.Pause(ctx)
_ = pause.Resume(ctx)
```

Use `EvenWhenPaused()` only for operational schedules that must keep running.
Cancel the context passed to `Run`, then call `Drain`, to implement an external
deployment interrupt. `Registry.Overview(after)` provides deterministic list
data, including next runs, for any caller-owned CLI, HTTP, or admin surface.

## Scheduler or sequencer

Choose `scheduler` for recurring wall-clock admission: cron calculation,
missed-run selection, multi-replica occurrence leases, overlap policy, and
dispatch at a due instant. Choose
[`sequencer`](https://github.com/faustbrian/go-sequencer) for durable,
dependency-ordered one-time or explicitly repeatable operations with attempt
history and reconciliation.

Do not use `scheduler` to order migrations or deployment operations, and do not
use `sequencer` merely to calculate recurring cron boundaries. When an
application needs both, keep time admission in `scheduler` and hand an explicit
operation request to `sequencer`; this module does not create that dependency
or a shared runtime. Use Kubernetes CronJobs instead for isolated
infrastructure commands. Use `workflow` when durable workflow history, timers,
activities, and compensation are the actual requirement; see
[`go-workflow`](https://github.com/faustbrian/go-workflow).

## Package and adapter selection

The root `scheduler` package owns definitions, immutable compilation, due
selection, execution, and runner lifecycle. Select optional packages by the
boundary they adapt:

| Need | Package | Ownership boundary |
|---|---|---|
| cron parsing only | `cron` | compiles explicit expressions; callers bound direct input; starts no runner |
| lease contract | `adapters/lease` | defines fenced ownership without selecting storage |
| local deterministic coordination | `memory` | process-local state; not restart durable |
| shared PostgreSQL coordination | `postgres` (nested module `postgres/v4`) | caller applies migrations and owns the pool |
| shared Valkey coordination | `valkey` (nested module `valkey/v4`) | caller owns a Valkey 9 client and namespace |
| durable job dispatch | `adapters/queue` | adapts a caller-owned `go-queue` backend |
| dispatch idempotency | `adapters/idempotency` (nested module `adapters/idempotency/v4`) | adapts a caller-owned idempotency store |
| service lifecycle | `adapters/service` (nested module `adapters/service/v4`) | adds runner and drain order to a `go-service` plan |
| HTTP administration | `adapters/http` | exposes inspection and recovery behind caller authentication |
| CLI administration | `adapters/cli` | writes inspection/control output through caller-owned streams |
| observations | `history`, `adapters/slog`, `adapters/otel` | retains bounded events or emits through caller facilities |
| deterministic tests | `schedulertest`, `adapters/lease/conformance` | provides fake time or validates a store implementation |

For a direct process, combine the root package, one lease store, and an
application `Executor`. `scheduler.NewTasks` builds that executor from one
`ExecutorFunc` per task. `Tasks.Compile` rejects each schedule whose task is
unbound, and `NewRunner` repeats that check for a `*Tasks` executor, so an
unbound task fails before anything runs. For durable work, use `schedulerqueue.Dispatcher` as that
executor. For an application already using `go-service`, construct
`schedulerservice.Options` from `adapters/service` and include caller-owned lease
and queue facilities;
`go-service` cancels and joins the runner task, the adapter drains it, and
facilities then stop in reverse order. Add `adapters/http` or `adapters/cli`
only to an authenticated application control surface. See the
[service lifecycle](docs/service-integration.md), [lease](docs/leases.md),
[dispatch](docs/dispatch-and-idempotency.md), and [composition recipe](docs/composition-recipes.md)
contracts before selecting those paths.

Version 3 removed the former `lease`, `queue`, `idempotency`, `schedulerservice`,
`schedulerhttp`, `schedulercli`, and `telemetry` paths; use the matching
`adapters/*` path. The split `slog` and `otel` observers replace the combined
`telemetry` observer and can be selected independently.

## Documentation

Use the [documentation index](docs/README.md) for the API, migration,
Kubernetes, operations, security, compatibility, and troubleshooting.

## Development

`scripts/check.sh test` runs the tests of every module in the repository, the
root and the nested backend and adapter modules, with the `integration` tag;
`scripts/check.sh` runs the same checks as CI. The live PostgreSQL and Valkey
tests skip unless `POSTGRES_URL` and `VALKEY_ADDRESS` are set; CI provides
both. See [CONTRIBUTING.md](CONTRIBUTING.md#verification)
for live-service variables and focused active fuzzing.

## Project resources

- [API reference](docs/api.md)
- [Examples](examples/README.md)
- [FAQ](docs/faq.md) and [troubleshooting](docs/troubleshooting.md)
- [Compatibility](COMPATIBILITY.md), [deprecation policy](DEPRECATION.md), and
  [changelog](CHANGELOG.md)
- [Support](SUPPORT.md), [security policy](SECURITY.md), and [license](LICENSE)
