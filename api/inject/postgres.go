package inject

import (
	"github.com/google/wire"
	"github.com/urfave/cli/v2"

	"github.com/evstrART/go_kit/postgres"
)

var postgresProviderSet = wire.NewSet(providePostgresClient) //nolint // wire usage

//nolint // temporary unused
func providePostgresClient(c *cli.Context) (*postgres.Client, error) {
	return postgres.NewClient(postgres.Config{
		User:       c.String("postgres-user"),
		Password:   c.String("postgres-password"),
		Host:       c.String("postgres-host"),
		DBName:     c.String("postgres-db-name"),
		DisableTLS: c.Bool("postgres-disable-tls"),
	})
}
