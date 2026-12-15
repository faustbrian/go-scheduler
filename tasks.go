package scheduler

import (
	"context"
	"errors"
	"fmt"
)

// ErrUnknownTask reports a schedule or occurrence whose task has no bound
// function in a Tasks router.
var ErrUnknownTask = errors.New("scheduler: unknown task")

// UnknownTaskError identifies the schedule naming a task that has no bound
// function. It unwraps to ErrUnknownTask.
type UnknownTaskError struct {
	// Schedule is the configured schedule name.
	Schedule string
	// Task is the task identity without a bound function.
	Task string
}

// Error reports the schedule and task names.
func (err *UnknownTaskError) Error() string {
	return fmt.Sprintf("%s: schedule %q names task %q", ErrUnknownTask, err.Schedule, err.Task)
}

// Unwrap returns ErrUnknownTask.
func (err *UnknownTaskError) Unwrap() error { return ErrUnknownTask }

// ExecutorFunc adapts a function to Executor.
type ExecutorFunc func(context.Context, Context) error

// Execute invokes the adapted function.
func (execute ExecutorFunc) Execute(ctx context.Context, scheduled Context) error {
	return execute(ctx, scheduled)
}

// Tasks routes each occurrence to the function bound to its schedule's task.
// It implements Executor. Construct it with NewTasks. Tasks.Compile rejects a
// schedule whose task is unbound, and NewRunner repeats that check when its
// executor is a *Tasks, so an unbound task fails before any run.
// A Tasks value is immutable and safe for concurrent use; the bound functions
// must be safe for the concurrency the runner allows.
type Tasks struct {
	functions map[string]ExecutorFunc
}

var _ Executor = (*Tasks)(nil)

// NewTasks copies functions keyed by task identity. A nil function counts as
// unbound, so a schedule naming it fails at Tasks.Compile.
func NewTasks(functions map[string]ExecutorFunc) *Tasks {
	bound := make(map[string]ExecutorFunc, len(functions))
	for task, function := range functions {
		if function != nil {
			bound[task] = function
		}
	}
	return &Tasks{functions: bound}
}

// Compile compiles schedules like Compile and additionally rejects each
// schedule whose task is unbound with an *UnknownTaskError, joined with any
// other compilation failure. A registry over MaxSchedules returns only the
// ErrResourceLimit failure. No partial registry is returned.
func (tasks *Tasks) Compile(schedules ...Schedule) (*Registry, error) {
	registry, err := Compile(schedules...)
	if errors.Is(err, ErrResourceLimit) {
		return nil, err
	}
	errs := tasks.unbound(schedules)
	if err != nil {
		errs = append([]error{err}, errs...)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return registry, nil
}

func (tasks *Tasks) unbound(schedules []Schedule) []error {
	var errs []error
	for _, schedule := range schedules {
		if _, bound := tasks.functions[schedule.Task]; !bound {
			errs = append(errs, &UnknownTaskError{Schedule: schedule.Name, Task: schedule.Task})
		}
	}
	return errs
}

// Execute invokes the function bound to scheduled.Schedule.Task. When called
// directly with a Context naming an unbound task, it returns an
// *UnknownTaskError without running anything; a Runner never does this because
// NewRunner rejects such registries.
func (tasks *Tasks) Execute(ctx context.Context, scheduled Context) error {
	function, bound := tasks.functions[scheduled.Schedule.Task]
	if !bound {
		return &UnknownTaskError{Schedule: scheduled.Schedule.Name, Task: scheduled.Schedule.Task}
	}
	return function(ctx, scheduled)
}
