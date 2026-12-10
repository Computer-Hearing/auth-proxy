module github.com/Computer-Hearing/auth-proxy/proxy

go 1.27.1

require (
	connectrpc.com/connect v1.21.1
	github.com/Computer-Hearing/auth-proxy/contracts/gen/go v0.0.0
	github.com/Computer-Hearing/auth-proxy/shared v0.0.0
	github.com/jackc/pgx/v5 v5.13.0
	google.golang.org/protobuf v1.36.12
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/Computer-Hearing/auth-proxy/contracts/gen/go => ../../contracts/gen/go

replace github.com/Computer-Hearing/auth-proxy/shared => ../../shared/go
