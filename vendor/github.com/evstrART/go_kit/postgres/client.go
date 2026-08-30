package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"

	// The blank import is used to ensure that the "github.com/jackc/pgx/v5/stdlib"
	// package's init functions are executed, which registers the PostgreSQL driver.
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/evstrART/go_kit/logger"
)

const (
	timezone                 = "utc"
	pingTimeout              = 1000 * time.Millisecond
	maxPingAttempts          = 10
	sleepTimeBetweenAttempts = 100
)

const (
	DefaultMaxOpenConns    = 5
	DefaultMaxIdleConns    = 2
	DefaultConnMaxLifetime = 45 * time.Second
	DefaultConnMaxIdleTime = 45 * time.Second
)

type (
	Config struct {
		// DB username
		User string
		// DB password
		Password string
		// DB host including port (e.g. "localhost:5432")
		Host string
		// DB name
		DBName string
		// Data schema (using as search_path)
		Schema          string
		MaxIdleConns    int
		MaxOpenConns    int
		ConnMaxLifetime time.Duration
		ConnMaxIdleTime time.Duration
		DisableTLS      bool

		// DB name for DB creation if not exists (default: postgres)
		DefaultDBName string
	}

	Client struct {
		*sqlx.DB
	}
)

// NewClient creates DB if it does not exist and returns Postgres client
func NewClient(config Config) (*Client, error) {
	if err := createDBIfNotExists(config); err != nil {
		return nil, errors.New("failed to connect to the default database: " + err.Error())
	}

	db, err := connect(config)
	if err != nil {
		return nil, err
	}

	logger.Infof(context.Background(), "Postgres client successfully connect to %v, dbname: %v "+
		"(max open conn:%v, max idle conn:%v, max lifetime: %v, max idle time: %v)",
		config.Host, config.DBName,
		config.MaxOpenConns, config.MaxIdleConns, config.ConnMaxLifetime, config.ConnMaxIdleTime,
	)

	return &Client{db}, nil
}

func (c *Client) Ping(ctx context.Context) error {
	return ping(ctx, c.DB)
}

func (c *Client) Close() error {
	return c.DB.Close()
}
