package scheduler_test

import (
	"context"
	"errors"
	"testing"
	"time"

	scheduler "github.com/faustbrian/go-scheduler/v4"
	"github.com/faustbrian/go-scheduler/v4/memory"
	"github.com/faustbrian/go-scheduler/v4/schedulertest"
)

func TestTasksCompileRejectsUnboundTasks(t *testing.T) {
	t.Parallel()

	bound := mustSchedule(t, "bound", "reports.generate")
	missing := mustSchedule(t, "missing", "reports.unknown")
	nilFunction := mustSchedule(t, "nil-function", "reports.nil")
	tasks := scheduler.NewTasks(map[string]scheduler.ExecutorFunc{
		"reports.generate": func(context.Context, scheduler.Context) error { return nil },
		"reports.nil":      nil,
	})

	registry, err := tasks.Compile(bound, missing, nilFunction)
	if registry != nil {
		t.Fatal("Compile() returned a partial registry")
	}
	if !errors.Is(err, scheduler.ErrUnknownTask) {
		t.Fatalf("Compile() error = %v, want ErrUnknownTask", err)
	}
	var unknown *scheduler.UnknownTaskError
	if !errors.As(err, &unknown) || unknown.Schedule != "missing" || unknown.Task != "reports.unknown" {
		t.Fatalf("Compile() error = %#v, want UnknownTaskError for missing", unknown)
	}
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok || len(joined.Unwrap()) != 2 {
		t.Fatalf("Compile() error = %v, want one error per unbound schedule", err)
	}
	if got := unknown.Error(); got != `scheduler: unknown task: schedule "missing" names task "reports.unknown"` {
		t.Fatalf("Error() = %q", got)
	}
}

func TestTasksCompileJoinsUnboundTasksWithCompilationErrors(t *testing.T) {
	t.Parallel()

	broken, err := scheduler.NewSchedule("broken", "reports.unknown", scheduler.Cron("not cron"))
	if err != nil {
		t.Fatalf("NewSchedule() error = %v", err)
	}
	_, err = scheduler.NewTasks(nil).Compile(broken)
	if !errors.Is(err, scheduler.ErrInvalidExpression) || !errors.Is(err, scheduler.ErrUnknownTask) {
		t.Fatalf("Compile() error = %v, want invalid expression and unknown task", err)
	}
}

func TestTasksRoutesOccurrencesToBoundFunctions(t *testing.T) {
	t.Parallel()

	failure := errors.New("generate failed")
	var calls []string
	functions := map[string]scheduler.ExecutorFunc{
		"reports.generate": func(_ context.Context, scheduled scheduler.Context) error {
			calls = append(calls, "generate:"+scheduled.Schedule.Name)
			return failure
		},
		"reports.prune": func(_ context.Context, scheduled scheduler.Context) error {
			calls = append(calls, "prune:"+scheduled.Schedule.Name)
			return nil
		},
	}
	tasks := scheduler.NewTasks(functions)
	delete(functions, "reports.prune")

	generate := mustSchedule(t, "nightly", "reports.generate")
	prune := mustSchedule(t, "weekly", "reports.prune")
	if _, err := tasks.Compile(generate, prune); err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	if err := tasks.Execute(context.Background(), scheduler.Context{Schedule: generate}); !errors.Is(err, failure) {
		t.Fatalf("Execute(generate) error = %v, want bound function error", err)
	}
	if err := tasks.Execute(context.Background(), scheduler.Context{Schedule: prune}); err != nil {
		t.Fatalf("Execute(prune) error = %v; NewTasks must copy the map", err)
	}
	if len(calls) != 2 || calls[0] != "generate:nightly" || calls[1] != "prune:weekly" {
		t.Fatalf("calls = %v", calls)
	}

	unbound := mustSchedule(t, "orphan", "reports.unknown")
	err := tasks.Execute(context.Background(), scheduler.Context{Schedule: unbound})
	var unknown *scheduler.UnknownTaskError
	if !errors.As(err, &unknown) || unknown.Schedule != "orphan" || unknown.Task != "reports.unknown" {
		t.Fatalf("Execute(unbound) error = %v, want UnknownTaskError", err)
	}
	if len(calls) != 2 {
		t.Fatalf("unbound task invoked a function: %v", calls)
	}
}

func TestExecutorFuncAdaptsFunction(t *testing.T) {
	t.Parallel()

	var executor scheduler.Executor = scheduler.ExecutorFunc(func(_ context.Context, scheduled scheduler.Context) error {
		if scheduled.Owner != "replica-a" {
			return errors.New("unexpected owner")
		}
		return nil
	})
	if err := executor.Execute(context.Background(), scheduler.Context{Owner: "replica-a"}); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
}

func TestWithoutOverlappingForUsesDuration(t *testing.T) {
	t.Parallel()

	schedule, err := scheduler.NewSchedule(
		"overlap-duration", "task", scheduler.EveryMinute(),
		scheduler.WithoutOverlappingFor(90*time.Second),
	)
	if err != nil {
		t.Fatalf("NewSchedule() error = %v", err)
	}
	if !schedule.WithoutOverlapping || schedule.OverlapPolicy != scheduler.OverlapSkip ||
		schedule.OverlapTTL != 90*time.Second || schedule.LeaseTTL != 90*time.Second {
		t.Fatalf("overlap = enabled %t, policy %v, ttl %v, lease %v",
			schedule.WithoutOverlapping, schedule.OverlapPolicy, schedule.OverlapTTL, schedule.LeaseTTL)
	}
	for name, ttl := range map[string]time.Duration{"zero": 0, "negative": -time.Minute} {
		_, err := scheduler.NewSchedule("overlap-"+name, "task", scheduler.EveryMinute(), scheduler.WithoutOverlappingFor(ttl))
		if !errors.Is(err, scheduler.ErrInvalidDuration) {
			t.Fatalf("WithoutOverlappingFor(%v) error = %v, want ErrInvalidDuration", ttl, err)
		}
	}
}

func mustSchedule(t *testing.T, name, task string) scheduler.Schedule {
	t.Helper()

	schedule, err := scheduler.NewSchedule(name, task, scheduler.EveryMinute())
	if err != nil {
		t.Fatalf("NewSchedule(%s) error = %v", name, err)
	}
	return schedule
}

func TestTasksCompileStopsAtResourceLimit(t *testing.T) {
	t.Parallel()

	schedule := mustSchedule(t, "first", "unbound")
	schedules := make([]scheduler.Schedule, scheduler.MaxSchedules+1)
	for index := range schedules {
		schedules[index] = schedule
	}
	_, err := scheduler.NewTasks(nil).Compile(schedules...)
	if !errors.Is(err, scheduler.ErrResourceLimit) || errors.Is(err, scheduler.ErrUnknownTask) {
		t.Fatalf("Compile(over limit) error = %v, want only ErrResourceLimit", err)
	}
}

func TestRunnerRoutesThroughTasksAndRejectsUnboundTasks(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, time.January, 4, 9, 0, 0, 0, time.UTC)
	clock := schedulertest.NewFakeClock(now)
	report := mustSchedule(t, "report", "reports.generate")
	var routed []string
	tasks := scheduler.NewTasks(map[string]scheduler.ExecutorFunc{
		"reports.generate": func(_ context.Context, scheduled scheduler.Context) error {
			routed = append(routed, scheduled.Schedule.Name+"@"+scheduled.Due.Format(time.RFC3339))
			return nil
		},
	})
	registry, err := tasks.Compile(report)
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	runner, err := scheduler.NewRunner(registry, memory.New(), tasks, scheduler.WithOwner("replica-a"), scheduler.WithClock(clock))
	if err != nil {
		t.Fatalf("NewRunner() error = %v", err)
	}
	if err := runner.Tick(context.Background(), now.Add(-time.Minute), now); err != nil {
		t.Fatalf("Tick() error = %v", err)
	}
	if len(routed) != 1 || routed[0] != "report@2027-01-04T09:00:00Z" {
		t.Fatalf("routed = %v", routed)
	}

	orphan := mustSchedule(t, "orphan", "reports.unknown")
	plain, err := scheduler.Compile(report, orphan)
	if err != nil {
		t.Fatalf("plain Compile() error = %v", err)
	}
	_, err = scheduler.NewRunner(plain, memory.New(), tasks, scheduler.WithOwner("replica-a"), scheduler.WithClock(clock))
	var unknown *scheduler.UnknownTaskError
	if !errors.As(err, &unknown) || unknown.Schedule != "orphan" || unknown.Task != "reports.unknown" {
		t.Fatalf("NewRunner(unbound) error = %v, want UnknownTaskError for orphan", err)
	}
}
