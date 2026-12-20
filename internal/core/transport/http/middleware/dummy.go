package middleware

import (
	"fmt"
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/logger"
)

func Dummy(s string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log := logger.FromContext(r.Context())

			log.Debug(fmt.Sprintf("-> before dummy: %s", s))

			next.ServeHTTP(w, r)

			log.Debug(fmt.Sprintf("<- after dummy: %s", s))
		})
	}
}
