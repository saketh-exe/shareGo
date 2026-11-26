module github.com/saketh-exe/shareGO

go 1.27.1

require (
	git.coopcloud.tech/decentral1se/iroh-go v0.0.0-20261117134334-4cc78b2f697a
	github.com/redis/go-redis/v9 v9.23.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/sync v0.24.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
)

replace git.coopcloud.tech/decentral1se/iroh-go => github.com/saketh-exe/iroh-go v0.0.0-20261126114948-84e2328f3ce7
