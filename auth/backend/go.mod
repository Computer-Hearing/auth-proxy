module github.com/Computer-Hearing/auth-proxy/auth

go 1.27.1

require (
	connectrpc.com/connect v1.21.1
	github.com/Computer-Hearing/auth-proxy/contracts/gen/go v0.0.0
	github.com/Computer-Hearing/auth-proxy/shared v0.0.0
	github.com/alicebob/miniredis/v2 v2.41.0
	github.com/jackc/pgx/v5 v5.13.0
	github.com/redis/go-redis/v9 v9.24.1
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	github.com/yuin/gopher-lua v1.1.1 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/crypto v0.60.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/Computer-Hearing/auth-proxy/contracts/gen/go => ../../contracts/gen/go

replace github.com/Computer-Hearing/auth-proxy/shared => ../../shared/go
