package migrate

import (
	"embed"
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

var (
	//go:embed migrations/*
	migrationFiles embed.FS
)

func Up(databaseURL string) {
	migrations, err := iofs.New(migrationFiles, "migrations")
	if err != nil {
		log.Fatalf("error with getting migrations: %s", err.Error())
	}

	migrator, err := migrate.NewWithSourceInstance("iofs", migrations, databaseURL)
	if err != nil {
		log.Fatal("migrate.New", err)
	}
	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatal("migrator.Up", err)
	}

	version, dirty, err := migrator.Version()
	if err != nil {
		log.Fatal("migrator.Version", err)
	}
	fmt.Printf("Appled version %d, dirty %t\n", version, dirty)
}

func CreateCleanDB(databaseURL, migrationsURL string) error {
	migrator, err := migrate.New(migrationsURL, databaseURL)
	if err != nil {
		return err
	}
	if err = migrator.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	version, dirty, err := migrator.Version()
	if err != nil {
		return err
	}
	fmt.Printf("Appled version %d, dirty %t\n", version, dirty)

	return nil
}

func TestPostgresMigrate(user, password, host, db string) {
	databaseURL := fmt.Sprintf(
		"postgres://%s:%s@%s/%s?sslmode=disable",
		user,
		password,
		host,
		db,
	)

	Up(databaseURL)
}
