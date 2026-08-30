package api //nolint // false positive

import (
	"github.com/evstrART/go_kit/rest"

	"service_tpl_go/api/rest/server"
)

type Container struct {
	RestServer rest.Server
	Resolver   *server.Resolver
}

// NewContainer creates a new application struct.
func NewContainer(
	restServer rest.Server,
	resolver *server.Resolver,
) Container {
	return Container{
		Resolver:   resolver,
		RestServer: restServer,
	}
}
