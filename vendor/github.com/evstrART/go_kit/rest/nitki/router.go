package nitki

import (
	"github.com/gin-gonic/gin"
	"github.com/gofiber/fiber/v2"

	goahttp "goa.design/goa/v3/http"

	"github.com/evstrART/go_kit/rest"
)

type router struct {
	app *fiber.App
}

func newRouter(app *fiber.App) rest.Router {
	return router{app: app}
}

func (r router) Gin() *gin.Engine {
	panic("gin is unsupported")
}

func (r router) Fiber() *fiber.App {
	return r.app
}

func (r router) GoaMuxer() goahttp.ResolverMuxer {
	panic("goa muxer is unsupported")
}
