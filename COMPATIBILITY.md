# Compatibility Policy

Each releasable directory is an independent Go module and follows semantic
versioning. Tags use `<module-directory>/v<version>`.

Before `v1`, minor releases MAY contain reviewed breaking changes, but every
break MUST be documented with migration guidance. Patch releases MUST remain
backward compatible. At and after `v1`, incompatible exported API or documented
behavior changes require a new major version.

Compatibility includes exported Go APIs, error classification, serialization,
protocol behavior, persistence schemas, environment variables, command output,
resource ownership, ordering, retry/idempotency semantics, and documented
defaults. A compile-compatible change can still be behaviorally breaking.

Specification-backed modules MUST NOT diverge from their declared standards.
Ambiguities require documented decisions and stable tests. Deprecated APIs
follow [`DEPRECATION.md`](DEPRECATION.md).

## Scheduler v4 migration

Version 4 moves the root module to `github.com/faustbrian/go-scheduler/v4`
and moves the backends that need heavy drivers into nested modules, so the
root module no longer requires pgx, valkey-go, go-idempotency, go-migrations
or go-service. Each nested module is released with its own
`<module-directory>/v4.x.y` tag and is added with its own `go get`:

| v3 import | v4 import |
|---|---|
| `github.com/faustbrian/go-scheduler/v3` | `github.com/faustbrian/go-scheduler/v4` |
| `github.com/faustbrian/go-scheduler/v3/<package>` | `github.com/faustbrian/go-scheduler/v4/<package>` |
| `github.com/faustbrian/go-scheduler/v3/postgres` | `github.com/faustbrian/go-scheduler/postgres/v4` |
| `github.com/faustbrian/go-scheduler/v3/valkey` | `github.com/faustbrian/go-scheduler/valkey/v4` |
| `github.com/faustbrian/go-scheduler/v3/adapters/idempotency` | `github.com/faustbrian/go-scheduler/adapters/idempotency/v4` |
| `github.com/faustbrian/go-scheduler/v3/adapters/service` | `github.com/faustbrian/go-scheduler/adapters/service/v4` |

`<package>` is every other package (`adapters/cli`, `adapters/http`,
`adapters/lease`, `adapters/lease/conformance`, `adapters/otel`,
`adapters/queue`, `adapters/slog`, `cron`, `examples/queue`, `history`,
`memory` and `schedulertest`), which stays in the root module. Package names
and behaviour are unchanged.

`WithoutOverlapping(minutes ...int)`, deprecated in v3.1.0, is removed as
announced. Replace `WithoutOverlapping()` with
`WithoutOverlappingFor(DefaultOverlapTTL)` and `WithoutOverlapping(n)` with
`WithoutOverlappingFor(n*time.Minute)`. The `Schedule.WithoutOverlapping`
field stays. Every other exported identifier is unchanged.

`adapters/idempotency` moves to `go-idempotency/v4`, which is built on
`go-migrations/v5`: `scheduleridempotency.New` now takes a
`go-idempotency/v4` `Store`. Move go-idempotency to `/v4` with it; occurrence
idempotency keys, fingerprints and the go-idempotency PostgreSQL ledger are
unchanged, so a database a v3 deployment migrated with go-migrations v4 needs
no ledger work. Build the go-idempotency PostgreSQL store's migration backend
from a dedicated `*pgxpool.Pool`, as go-migrations v5 requires.

The OpenTelemetry instrumentation scope follows the root module path and
becomes `github.com/faustbrian/go-scheduler/v4`; move dashboard and alert
selectors keyed on the `/v3` scope. Metric names and units, lease keys and the
PostgreSQL lease schema are unchanged, so v3 and v4 replicas coordinate during
a rolling upgrade.

## Scheduler v3 migration

The packages under `adapters/` are the only integration paths. The
top-level integration paths and the combined `telemetry` observer were removed
in v3; compose `adapters/slog` and `adapters/otel` instead.

`adapters/lease` owns the lease contract used by the root scheduler and its
storage backends. Version 3 removed the v2 compatibility packages; their
implementations now live at the matching `adapters/*` paths with the same
package names except `schedulerqueue`, `schedulerlease` and
`scheduleridempotency`.

The v3 scheduler module requires `go-telemetry/v4`, `go-idempotency/v3`,
`go-queue/v2` and `go-service/v3`. Applications migrating from scheduler v2
must update scheduler import paths to `/v3` and move those dependencies with
it. The OpenTelemetry instrumentation scope is now
`github.com/faustbrian/go-scheduler/v3`; move dashboard and alert selectors
keyed on the previous `github.com/faustbrian/go-scheduler` scope. Metric names
and units are unchanged. Lease keys, the PostgreSQL schema and occurrence
idempotency identities are unchanged, so v2 and v3 scheduler replicas
coordinate during a rolling upgrade. Applications that apply the
go-idempotency PostgreSQL migration move to the go-migrations v4 ledger:
stop every older migration runner and complete the
[ledger name upgrade](https://github.com/faustbrian/go-migrations/blob/v4.0.0/docs/operations.md#ledger-name-upgrade) before the first v4 run.
