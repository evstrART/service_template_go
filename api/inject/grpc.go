package inject

import (
	"github.com/google/wire"
	"github.com/urfave/cli/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var grpcProviderSet = wire.NewSet(provideAuthConnection) //nolint // wire usage

//nolint // temporary unused
func provideAuthConnection(c *cli.Context) (*grpc.ClientConn, error) {
	return grpc.NewClient(c.String("auth-host"), grpc.WithTransportCredentials(insecure.NewCredentials()))
}
