package postgres

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/uptrace/opentelemetry-go-extra/otelsql"
	"github.com/uptrace/opentelemetry-go-extra/otelsqlx"

	semconv "go.opentelemetry.io/otel/semconv/v1.12.0"
)

func connect(config Config) (*sqlx.DB, error) {
	sslMode := "require"
	if config.DisableTLS {
		sslMode = "disable"
	}

	query := make(url.Values)

	query.Set("sslmode", sslMode)
	query.Set("timezone", timezone)

	if config.Schema != "" {
		query.Set("search_path", config.Schema)
	}

	dbURL := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(config.User, config.Password),
		Host:     config.Host,
		Path:     config.DBName,
		RawQuery: query.Encode(),
	}

	db, err := otelsqlx.Open("pgx", dbURL.String(),
		otelsql.WithAttributes(semconv.DBSystemPostgreSQL))
	if err != nil {
		return nil, err
	}

	if config.MaxIdleConns == 0 {
		db.SetMaxIdleConns(DefaultMaxIdleConns)
	} else {
		db.SetMaxIdleConns(config.MaxIdleConns)
	}

	if config.MaxOpenConns == 0 {
		db.SetMaxOpenConns(DefaultMaxOpenConns)
	} else {
		db.SetMaxOpenConns(config.MaxOpenConns)
	}

	if config.ConnMaxLifetime == 0 {
		db.SetConnMaxLifetime(DefaultConnMaxLifetime)
	} else {
		db.SetConnMaxLifetime(config.ConnMaxLifetime)
	}

	if config.ConnMaxIdleTime == 0 {
		db.SetConnMaxIdleTime(DefaultConnMaxIdleTime)
	} else {
		db.SetConnMaxIdleTime(config.ConnMaxIdleTime)
	}

	if err := ping(context.Background(), db); err != nil {
		return nil, fmt.Errorf("failed to ping the database: %s."+
			"Please check DB existence, username and his password, Postgres status",
			config.Host,
		)
	}

	return db, nil
}

func ping(ctx context.Context, db *sqlx.DB) error {
	if _, ok := ctx.Deadline(); ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, pingTimeout)
		defer cancel()
	}

	for attempts := 1; ; attempts++ {
		err := db.Ping()
		if err == nil {
			break
		}

		if attempts == maxPingAttempts {
			return err
		}

		time.Sleep(time.Duration(attempts) * sleepTimeBetweenAttempts * time.Millisecond)
	}

	// Simple query request for checking connection
	var result bool

	return db.QueryRowContext(ctx, "SELECT true").Scan(&result)
}
