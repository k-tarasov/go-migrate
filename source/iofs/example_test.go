//go:build go1.16

package iofs_test

import (
	"embed"
	"log"

	"github.com/k-tarasov/go-migrate"
	_ "github.com/k-tarasov/go-migrate/database/pgx/v5"
	"github.com/k-tarasov/go-migrate/source/iofs"
)

//go:embed testdata/migrations/*.sql
var fs embed.FS

func Example() {
	d, err := iofs.New(fs, "testdata/migrations")
	if err != nil {
		log.Fatal(err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", d, "pgx5://postgres@localhost/postgres?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	err = m.Up()
	if err != nil {
		// ...
	}
	// ...
}
