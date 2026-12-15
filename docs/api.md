# API reference

[Documentation map](index.md) · [Repository README](../README.md)
[Next: Operations and recovery](operations.md)

## Definitions and registry

`NewSchedule(name, task, interval, options...)` admits selected resource limits
and copies a definition. Its public fields remain mutable; use the builder
and do not mutate published values concurrently. Custom options and callback
closures are trusted, not frozen. `Compile` validates cron/location inputs,
rejects
duplicate names, and returns a privately held `Registry`. Registry methods return
copies and provide `Schedules`, `Next`, and bounded `Due` calculations.

The `cron` package exposes the same five-field, optional-seconds, last-day, and
descriptor compiler used by the registry. It returns a small `Schedule`
interface and typed expression and time-zone errors without exposing the
underlying parser type. Future-boundary search covers a complete 400-year
Gregorian cycle, including the eight-year leap-day gap across non-leap
centuries such as 2100.

Schedule options cover version, timezone, parameters, environments, date
bounds, enablement, maintenance, deterministic jitter, missed-run policy,
overlap policy, one-server ownership, background execution, conditions, hooks,
metadata, pause exemption, and runtime deadline. `WithoutOverlappingFor(ttl)`
uses the skip policy with a `time.Duration` lease TTL; `DefaultOverlapTTL` is
24 hours. The deprecated `WithoutOverlapping(minutes...)` form is removed in
v4.

`NewTasks` binds an `ExecutorFunc` to each task identity and implements
`Executor`, so applications need no dispatch switch. `Tasks.Compile` compiles
like `Compile` and also fails with an `*UnknownTaskError` (`ErrUnknownTask`)
for each schedule whose task is unbound. `NewRunner` applies the same check
when its executor is a `*Tasks`, so a registry from plain `Compile` cannot
start with an unbound task.
`OnOneServer()` uses an independent one-hour occurrence TTL. The lower-level
`WithoutOverlap` and `WithOneServer` options remain available for explicit Go
durations and overlap policies. Version, expression, timezone, parameters, and
jitter participate in revision identity. `CoordinationID` is stable across
version and timing changes for the same name, task, and parameters so rolling
replicas share occurrence, overlap, and idempotency keys.

## Frequency and constraints

`Cron` accepts standard five-field expressions, six-field expressions with a
leading seconds field, `L` as the day of month, and supported descriptors.
Convenience intervals cover the corresponding Laravel frequencies:

- seconds: `EverySecond`, `EveryTwoSeconds`, `EveryFiveSeconds`,
  `EveryTenSeconds`, `EveryFifteenSeconds`, `EveryTwentySeconds`, and
  `EveryThirtySeconds`;
- minutes: `EveryMinute`, `EveryTwoMinutes`, `EveryThreeMinutes`,
  `EveryFourMinutes`, `EveryFiveMinutes`, `EveryTenMinutes`,
  `EveryFifteenMinutes`, and `EveryThirtyMinutes`;
- hours: `Hourly`, `HourlyAt`, `EveryOddHour`, `EveryTwoHours`,
  `EveryThreeHours`, `EveryFourHours`, and `EverySixHours`;
- calendar periods: `Daily`, `DailyAt`, `At`, `TwiceDaily`, `TwiceDailyAt`,
  `DaysOfMonth`, `Weekly`, `WeeklyOn`, `Monthly`, `MonthlyOn`,
  `TwiceMonthly`, `LastDayOfMonth`, `Quarterly`, `QuarterlyOn`, `Yearly`, and
  `YearlyOn`.

The hour-frequency helpers accept zero or one minute argument; omitting it uses
minute zero. Local time strings use `H:MM` or `HH:MM`. `WeeklyOn` uses
`time.Weekday`, and `YearlyOn` uses `time.Month`.

Recurring constraints are applied to compiled boundaries before missed-run
policy selection. Use `WithWeekdays`, `WithWeekends`, the seven named weekday
options, or `WithDays` for weekday limits. Use `WithBetween` and
`WithUnlessBetween` for inclusive recurring local-time windows, including
windows that cross midnight. The schedule's `WithTimezone` value controls both
calendar frequencies and recurring constraints.

`WithCondition` implements Laravel's `when`; multiple conditions must all
allow the occurrence. `WithSkip` is its inverse. `WithEnvironments` restricts
the definition, and the runner selects its current environment with
`WithEnvironment`.

## Runner

`NewRunner` requires a registry, `schedulerlease.Store` from `adapters/lease`,
`Executor`, and owner name.
`Run` sleeps until the exact next occurrence through an injectable `Clock`.
`RunFrom` first applies each schedule's bounded missed-run policy strictly
after a caller-supplied non-zero cursor, then continues the same schedule loop
without a startup gap.
`Tick` exposes deterministic range processing. `Drain` rejects new ticks and
does not cancel Run or active work: cancel their contexts first. It waits for
in-flight decisions, foreground and background managed executions,
and callbacks until its context ends. `RunInBackground()` lets `Tick` continue
starting later due tasks before that execution completes. Its eventual failure
is emitted through failure and completed lifecycle events rather than returned
from the already-completed `Tick` call.

`PauseSource` is the read-only runner dependency. `PauseController` is the
write boundary for application-owned HTTP handlers, commands, or automatic
backpressure controls. `WithPauseSource` enables pause checks, and
`EvenWhenPaused` exempts an operational schedule. Each tick reads one lazy
pause-state snapshot under the bounded lease operation deadline. Lookup failure
fails affected occurrences instead of running them, and a paused occurrence
emits `EventSkipped` with `ErrPaused`. Pause state has no expiry.
`PauseState` is a concurrency-safe process-local implementation; replicas must
instead share an application-owned persistent implementation.

`Executor` is the only work boundary. Use `schedulerqueue.Dispatcher` from
`adapters/queue` for durable work.
`RunTimeout` bounds how long a tick waits even when an in-process executor
ignores cancellation. Such an executor remains tracked, retains its overlap
lease, and occupies one of 128 execution slots until it returns. Configure the
bound with `WithMaxConcurrentExecutions`; capacity exhaustion returns
`ErrExecutionCapacity`. Go cannot forcibly terminate arbitrary application
code, so in-process executors remain suitable only for short operational work.

Every lease backend call receives a five-second default context deadline,
configurable with
`WithLeaseOperationTimeout`. Conditions, hooks, and observers have a one-second
default wait deadline and share 128 managed slots. Configure these with
`WithCallbackTimeout` and `WithMaxConcurrentCallbacks`. A condition timeout or
capacity failure fails the occurrence. Lifecycle hooks and observers are
best-effort once callback capacity is exhausted.

## Service lifecycle

`schedulerservice.New` from `adapters/service` constructs a concrete
correlation-aware runner from a
caller-owned registry, lease store, executor, and runner options. `Plan`
returns one long-running task plus a final drain component. Under `service`,
task cancellation stops new scheduling and `Runner.Drain` attempts to join
retained executions before facility Stop callbacks. Service v1.1.2 still
attempts later stops when Drain fails; successful join must not be inferred
from a shutdown timeout.

Every occurrence starts a new workflow through `correlation/adapters/schedule` by
default. `CorrelationTrustedMetadata` explicitly continues trusted correlation
fields embedded in application-owned schedule metadata. See
[service lifecycle integration](service-integration.md) for ownership,
readiness, failure, and repeated-shutdown semantics.

## Ownership

`schedulerlease.Store` from `adapters/lease` defines `Acquire`, `Heartbeat`,
`Release`, `Inspect`, `Recover`,
and `Capabilities`. Every successful takeover receives a larger fencing token.
Completion-sensitive downstream writes must reject tokens lower than the
largest token already observed.

`postgres.New` and `postgres.SchemaMigration` retain the default
`public.scheduler_leases` table. Services that own a dedicated PostgreSQL
schema use `postgres.NewWithSchema` and `postgres.SchemaMigrationFor`; the
schema must already exist and its lower-case identifier is validated before
SQL is generated or a store is constructed.

Overlap leases are renewed every third of their TTL by default while execution
is active. `WithHeartbeatInterval` selects an explicit positive cadence and
runner construction rejects an interval at or beyond any overlap lease TTL.
The runner rejects overlap schedules when the store does not advertise
heartbeat support. A heartbeat failure cancels the execution context and is
reported as an execution failure.

## Events

Runner events are `before`, `success`, `failure`, `skipped`, `overlap`,
`finished`, and `completed`. `finished` and the `After` hook occur after the
runner finishes waiting for started work. Timeout or heartbeat failure can emit
them while an executor still runs; neither event proves cleanup or lease release.
Emission order is
`before`, `success` or `failure`, `finished`, then `completed`. The terminal
`completed` emission also covers skips and failures before execution.
`Event.Background` identifies schedules configured with `RunInBackground`; the core intentionally
does not capture task output or add a separate background-finished event.
Per-schedule hooks and global observers are panic-contained and bounded by the
runner callback wait and capacity. Timed-out callbacks retain slots until actual
return and can complete out of order; saturated lifecycle callbacks are omitted.
`history.Buffer` is a bounded observer. `schedulerslog.Observer` and
`schedulerotel.Observer` from the target-specific adapters emit structured
logs, metrics, and spans.

## Control surfaces

`Registry.Overview(after)` combines copied definitions and enabled next-run
instants for caller-owned inspection surfaces. The built-in HTTP list accepts
an optional `after` query and the CLI list accepts optional `--after`; both add
next-run data without owning the trigger time.

The HTTP handler supports schedule list, registry validation, next, due,
boundary testing, and fenced recovery under `/v1`. The CLI supports `list`,
`validate`, `next`, `due`, `test`, `unlock`/`recover`, and `clear-cache`.
`Registry.ClearCache` provides the same configured-overlap cleanup to embedded
control surfaces. Neither surface executes arbitrary commands.

Schedule grouping remains ordinary Go construction: applications should share
functions that append fully constructed schedules or common option slices.
There is no mutable first-class group object. Durable scheduled jobs use
`schedulerqueue.Dispatcher` from `adapters/queue` and its explicit envelope;
queue names and connections stay
in the application adapter instead of the schedule definition. Runner
interruption is context cancellation followed by `Drain`, so applications can
trigger it from deployment or administrative control without a scheduler-owned
command. Built-in lease stores remain memory, PostgreSQL, and Valkey; other
cache systems can implement `schedulerlease.Store` when an application actually needs
them.
