module designsoft.local/diag

go 1.23.0

require designsoft.dev/sdk v0.1.0-rc.5

require (
	go.etcd.io/bbolt v1.4.3
	golang.org/x/sys v0.29.0 // indirect
)

replace designsoft.dev/sdk => ../SDK/go
