//go:build wireinject

package inject

import (
	"context"

	"github.com/google/wire"
	"github.com/urfave/cli/v2"

	"service_tpl_go/api"
)

func InitializeApplication(c *cli.Context, appCtx context.Context) (api.Container, error) {
	wire.Build(
		serverSet,
		servicesSet,
		api.NewContainer,
	)
	return api.Container{}, nil
}
