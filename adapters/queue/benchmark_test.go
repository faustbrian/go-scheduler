package schedulerqueue_test

import (
	"context"
	"testing"

	scheduler "github.com/faustbrian/go-scheduler/v3"
	schedulerqueue "github.com/faustbrian/go-scheduler/v3/adapters/queue"
)

// BenchmarkDispatchEnvelope measures JSON dispatch of one prebuilt parameterized
// occurrence to a fake queue retaining only the latest message; transport IO
// and setup are excluded.
func BenchmarkDispatchEnvelope(b *testing.B) {
	backend := &fakeQueue{}
	dispatcher := succeeded[*schedulerqueue.Dispatcher](b)(schedulerqueue.New(backend))
	schedule, _ := scheduler.NewSchedule(
		"report", "reports.generate", scheduler.Daily(),
		scheduler.WithParameters(map[string]any{"tenant": "acme"}),
	)
	scheduled := scheduler.Context{Schedule: schedule, IdempotencyKey: "key"}
	b.ResetTimer()
	for range b.N {
		if err := dispatcher.Execute(context.Background(), scheduled); err != nil {
			b.Fatal(err)
		}
	}
}

// succeeded fails the test when a constructor returns an error.
func succeeded[T any](t testing.TB) func(T, error) T {
	t.Helper()
	return func(value T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatalf("unexpected error = %v", err)
		}
		return value
	}
}
