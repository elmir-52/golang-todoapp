package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	httpmiddleware "github.com/elmir-52/golang-todoapp/internal/core/transport/http/middleware"
	"go.uber.org/zap"
)

type HTTPServer struct {
	mux    *http.ServeMux
	config Config
	log    *logger.Logger

	middleware []httpmiddleware.Middleware
}

func NewHTTPServer(
	config Config,
	log *logger.Logger,

	middleware ...httpmiddleware.Middleware,
) *HTTPServer {
	return &HTTPServer{
		mux:        http.NewServeMux(),
		config:     config,
		log:        log,
		middleware: middleware,
	}
}

func (s *HTTPServer) RegisterApiRouters(routers ...*APIVersionRouter) {
	for _, router := range routers {
		prefix := fmt.Sprintf("/%s/%s", "api", router.apiVersion)

		s.mux.Handle(
			prefix+"/",
			http.StripPrefix(prefix, router),
		)
	}
}

func (s *HTTPServer) Run(ctx context.Context) error {
	mux := httpmiddleware.ChainMiddleWare(s.mux, s.middleware...)

	server := http.Server{
		Addr:    s.config.Addr,
		Handler: mux,
	}

	errCh := make(chan error, 1)

	go func() {
		defer close(errCh)

		s.log.Warn("start HTTP server", zap.String("addr", s.config.Addr))

		err := server.ListenAndServe()
		if !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("failed to start HTTP server: %w", err)
		}
	case <-ctx.Done():
		s.log.Warn("shutdown HTTP server...")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			s.config.ShutdownTimeout,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()

			return fmt.Errorf("failed to shutdown HTTP server: %w", err)
		}

		s.log.Warn("HTTP server correct stopped")
	}

	return nil
}
