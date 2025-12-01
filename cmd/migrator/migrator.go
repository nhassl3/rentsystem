package main

import (
	"errors"
	"flag"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

var (
	storagePath, migrationsPath, migrationsTable string
	down                                         bool
)

func init() {
	flag.StringVar(&storagePath, "storage-path", "", "Path to a directory containing migration files")
	flag.StringVar(&migrationsPath, "migrations-path", "", "Path to a directory containing migration files")
	flag.StringVar(&migrationsTable, "migrations-table", "migrations", "Path to a table containing migration files")
	flag.BoolVar(&down, "down", false, "Downgrade all migrations")
}

func main() {
	flag.Parse()

	if migrationsPath == "" {
		panic("migrations path is required")
	}

	if storagePath == "" {
		panic("storage path is required")
	}

	m, err := migrate.New(
		"file://"+migrationsPath,
		"sqlite3://"+storagePath+"?x-migrations-table="+migrationsTable,
	)
	if err != nil {
		panic(err)
	}
	defer m.Close()

	if down {
		if err := m.Down(); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				fmt.Println("No migrations found")
				return
			}
			panic(err)
		}
	} else {
		if err := m.Up(); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				fmt.Println("No migrations found")
				return
			}
			panic(err)
		}
	}

	fmt.Println("Migrations successfully migrated")
}
