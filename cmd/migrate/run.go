package migrate

import (
	"fmt"

	"github.com/urfave/cli/v2"

	migrate "service_tpl_go/internal/data/schema"
)

var Cmd = cli.Command{
	Name:  "migrate",
	Usage: "set actual version migration",
	Flags: cmdFlags,
	OnUsageError: func(c *cli.Context, _ error, _ bool) error {
		return cli.ShowCommandHelp(c, "migrate")
	},
	Action: run,
}

func run(c *cli.Context) error {
	migrate.Up(
		fmt.Sprintf(
			"postgres://%s:%s@%s/%s?sslmode=disable",
			c.String("postgres-user"),
			c.String("postgres-password"),
			c.String("postgres-host"),
			c.String("postgres-db-name"),
		),
	)

	return nil
}
