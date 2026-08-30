package inject

import (
	"context"
	"errors"

	"github.com/google/wire"
	"github.com/urfave/cli/v2"

	"github.com/evstrART/go_kit/mq"
)

var mqProviderSet = wire.NewSet(provideRabbitMqClient) //nolint // wire usage

//nolint // temporary unused
func provideRabbitMqClient(ctx context.Context, c *cli.Context) (*mq.Client, error) {
	mqClient := mq.NewClient(c.String("mq-host"))
	if err := mqClient.Connect(ctx); err != nil {
		return nil, errors.New("error with connecting to mqClient: " + err.Error())
	}

	return mqClient, nil
}
