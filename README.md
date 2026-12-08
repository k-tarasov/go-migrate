# migrate

Database migrations written in Go, forked from [golang-migrate/migrate](https://github.com/golang-migrate/migrate)
and trimmed down for MWF-CLOUD.

Only the [PGX v5](database/pgx/v5) database driver (`pgx5`) and the
[file](source/file) / [iofs](source/iofs) migration sources are kept.

## Usage

```go
import (
	"git.vimpelcom.ru/products/mwf-cloud/libs/migrate"
	_ "git.vimpelcom.ru/products/mwf-cloud/libs/migrate/database/pgx/v5"
	_ "git.vimpelcom.ru/products/mwf-cloud/libs/migrate/source/file"
)

m, err := migrate.New(
	"file://migrations",
	"pgx5://user:pass@localhost:5432/db?sslmode=disable",
)
if err != nil {
	log.Fatal(err)
}
if err := m.Up(); err != nil && err != migrate.ErrNoChange {
	log.Fatal(err)
}
```

Migrations embedded with `embed.FS` go through the `iofs` source instead of `file`.

## CLI

```sh
make build            # -> build/migrate

./build/migrate -source file://migrations -database 'pgx5://user:pass@localhost:5432/db?sslmode=disable' up
```

See [cmd/migrate](cmd/migrate) for details.

## Development

```sh
make build
make test
```

## License

[MIT](LICENSE)
