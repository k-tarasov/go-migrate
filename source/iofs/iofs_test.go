//go:build go1.16

package iofs_test

import (
	"testing"

	"git.vimpelcom.ru/products/mwf-cloud/libs/migrate/source/iofs"
	st "git.vimpelcom.ru/products/mwf-cloud/libs/migrate/source/testing"
)

func Test(t *testing.T) {
	// reuse the embed.FS set in example_test.go
	d, err := iofs.New(fs, "testdata/migrations")
	if err != nil {
		t.Fatal(err)
	}

	st.Test(t, d)
}
