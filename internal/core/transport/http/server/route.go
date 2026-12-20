package server

import (
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/middleware"
)

type Route struct {
	Method     string
	Path       string
	Handler    http.HandlerFunc
	Middleware []middleware.Middleware
}

func (r *Route) UseMiddleware() http.Handler {
	return middleware.ChainMiddleWare(r.Handler, r.Middleware...)
}
