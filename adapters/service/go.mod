module github.com/faustbrian/go-scheduler/adapters/service/v4

go 1.27.0

require (
	github.com/faustbrian/go-correlation v1.1.4
	github.com/faustbrian/go-scheduler/v4 v4.0.0
	github.com/faustbrian/go-service/v3 v3.4.0
)

require (
	github.com/faustbrian/go-cli/v2 v2.0.0 // indirect
	github.com/faustbrian/go-identifier/v2 v2.0.1 // indirect
	github.com/jackc/pgx/v5 v5.11.0 // indirect
	github.com/robfig/cron/v3 v3.0.1 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
)

replace github.com/faustbrian/go-scheduler/v4 => ../../
