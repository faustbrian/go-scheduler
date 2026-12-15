package scheduler_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	scheduler "github.com/faustbrian/go-scheduler/v3"
)

func ExampleNewSchedule() {
	schedule, err := scheduler.NewSchedule(
		"nightly-report",
		"reports.generate",
		scheduler.DailyAt("03:30"),
		scheduler.WithTimezone("Europe/Helsinki"),
		scheduler.WithoutOverlappingFor(30*time.Minute),
	)
	if err != nil {
		fmt.Println("invalid schedule:", err)
		return
	}
	tasks := scheduler.NewTasks(map[string]scheduler.ExecutorFunc{
		"reports.generate": func(context.Context, scheduler.Context) error { return nil },
	})
	registry, err := tasks.Compile(schedule)
	if err != nil {
		fmt.Println("compile failed:", err)
		return
	}
	next, _ := registry.Next("nightly-report", time.Date(2027, time.January, 10, 12, 0, 0, 0, time.UTC))
	fmt.Println(schedule.Timezone, schedule.OverlapTTL)
	fmt.Println(next.UTC().Format(time.RFC3339))

	orphan, _ := scheduler.NewSchedule("cleanup", "reports.prune", scheduler.Daily())
	_, err = tasks.Compile(schedule, orphan)
	fmt.Println(errors.Is(err, scheduler.ErrUnknownTask))
	// Output:
	// Europe/Helsinki 30m0s
	// 2027-01-11T01:30:00Z
	// true
}

func ExampleRegistry_Next() {
	schedule, _ := scheduler.NewSchedule(
		"early-sync",
		"sync.run",
		scheduler.DailyAt("03:30"),
		scheduler.WithTimezone("Europe/Helsinki"),
	)
	registry, _ := scheduler.Compile(schedule)
	helsinki, _ := time.LoadLocation("Europe/Helsinki")

	// 03:30 does not exist on 2027-03-28: Helsinki clocks jump from 03:00 to
	// 04:00, so that day has no run. On 2027-10-31 03:30 occurs twice, once in
	// summer time and once in winter time, and both physical instants run.
	after := time.Date(2027, time.March, 27, 12, 0, 0, 0, helsinki)
	for range 2 {
		after, _ = registry.Next("early-sync", after)
		fmt.Println(after.In(helsinki).Format("2006-01-02 15:04 MST"), after.UTC().Format("15:04Z"))
	}
	after = time.Date(2027, time.October, 30, 12, 0, 0, 0, helsinki)
	for range 3 {
		after, _ = registry.Next("early-sync", after)
		fmt.Println(after.In(helsinki).Format("2006-01-02 15:04 MST"), after.UTC().Format("15:04Z"))
	}
	// Output:
	// 2027-03-29 03:30 EEST 00:30Z
	// 2027-03-30 03:30 EEST 00:30Z
	// 2027-10-31 03:30 EEST 00:30Z
	// 2027-10-31 03:30 EET 01:30Z
	// 2027-11-01 03:30 EET 01:30Z
}
