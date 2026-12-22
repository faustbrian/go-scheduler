module github.com/faustbrian/go-scheduler/adapters/idempotency/v4

go 1.27.0

require (
	github.com/faustbrian/go-idempotency/v4 v4.0.0
	github.com/faustbrian/go-scheduler/v4 v4.0.0
)

require (
	github.com/faustbrian/go-clock v1.2.1 // indirect
	github.com/faustbrian/go-migrations/v5 v5.0.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.13.0 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/robfig/cron/v3 v3.0.1 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

replace github.com/faustbrian/go-scheduler/v4 => ../../
