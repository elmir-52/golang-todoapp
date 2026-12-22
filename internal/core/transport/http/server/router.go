package server

import (
	"fmt"
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/middleware"
)

type ApiVersion string

const (
	ApiVersion1 = ApiVersion("v1")
	ApiVersion2 = ApiVersion("v2")
	ApiVersion3 = ApiVersion("v3")
)

type APIVersionRouter struct {
	*http.ServeMux
	apiVersion ApiVersion
	middleware []middleware.Middleware
}

func NewApiVersionRouter(
	apiVersion ApiVersion,
	middleware ...middleware.Middleware,
) *APIVersionRouter {
	return &APIVersionRouter{
		ServeMux:   http.NewServeMux(),
		apiVersion: apiVersion,
		middleware: middleware,
	}
}

func (r *APIVersionRouter) UseMiddleware() http.Handler {
	return middleware.ChainMiddleWare(r, r.middleware...)
}

func (r *APIVersionRouter) RegisterRoutes(routes ...Route) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)

		r.Handle(pattern, route.UseMiddleware())
	}
}
