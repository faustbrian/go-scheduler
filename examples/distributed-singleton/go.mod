module github.com/faustbrian/go-scheduler/examples/distributed-singleton

go 1.27.0

replace (
	github.com/faustbrian/go-scheduler/postgres/v4 => ../../postgres
	github.com/faustbrian/go-scheduler/v4 => ../../
	github.com/faustbrian/go-scheduler/valkey/v4 => ../../valkey
)

require (
	github.com/faustbrian/go-scheduler/postgres/v4 v4.0.0
	github.com/faustbrian/go-scheduler/v4 v4.0.0
	github.com/faustbrian/go-scheduler/valkey/v4 v4.0.0
	github.com/jackc/pgx/v5 v5.13.0
	github.com/valkey-io/valkey-go v1.0.81
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/robfig/cron/v3 v3.0.1 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)
