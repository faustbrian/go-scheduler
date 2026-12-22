module github.com/faustbrian/go-scheduler/valkey/v4

go 1.27.0

require (
	github.com/faustbrian/go-scheduler/v4 v4.0.0
	github.com/valkey-io/valkey-go v1.0.81
	github.com/valkey-io/valkey-go/mock v1.0.81
	go.uber.org/mock v0.6.0
)

require golang.org/x/sys v0.51.0 // indirect

replace github.com/faustbrian/go-scheduler/v4 => ../
