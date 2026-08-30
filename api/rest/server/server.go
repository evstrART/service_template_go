package server

import "github.com/evstrART/go_kit/rest"

type Resolver struct {
	server rest.Server
}

const (
	// TODO: update API Path. Use kebab-case!
	APIPrefix  = "service-template/api"
	APIVersion = "v1"
	pathPrefix = APIPrefix + "/" + APIVersion
)

func NewResolver(server rest.Server) *Resolver {
	resolver := &Resolver{
		server: server,
	}

	server.InitMonitoringRoutes(pathPrefix)

	resolver.initRoutes()

	return resolver
}

func (r *Resolver) initRoutes() {
	r.server.Router().Fiber().Get(pathPrefix+"/ping", r.ping)
}
