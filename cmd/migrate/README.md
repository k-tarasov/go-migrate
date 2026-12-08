# migrate CLI

Built from this repository. Only the `pgx5` database driver and the `file` / `iofs`
migration sources are compiled in.

## Build

```sh
make build            # -> build/migrate
make install          # -> $GOBIN/migrate
```

Version is injected from `git describe` via `-X main.Version`.

## Usage

```sh
migrate -source file://migrations -database 'pgx5://user:pass@localhost:5432/db?sslmode=disable' up
migrate -path ./migrations -database 'pgx5://...' version
migrate -path ./migrations -database 'pgx5://...' down 1
migrate create -ext sql -dir migrations -seq add_users
```

Run `migrate -help` for the full flag and command list.
