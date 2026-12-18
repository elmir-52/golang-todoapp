package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	httpmiddleware "github.com/elmir-52/golang-todoapp/internal/core/transport/http/middleware"
	httpserver "github.com/elmir-52/golang-todoapp/internal/core/transport/http/server"
	usershttp "github.com/elmir-52/golang-todoapp/internal/features/users/transport/http"
	"go.uber.org/zap"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()

	log, err := logger.NewLogger(logger.NewConfigMust())
	if err != nil {
		fmt.Println("failed to init application logger:", err)
		os.Exit(1)
	}
	defer log.Close()

	log.Debug("starting TODO application...")

	usersHTTPHandler := usershttp.NewUsersHTTPHandler(nil)
	routes := usersHTTPHandler.Routes()

	apiVersionRouter := httpserver.NewApiVersionRouter(httpserver.ApiVersion1)
	apiVersionRouter.RegisterRoutes(routes...)

	httpServer := httpserver.NewHTTPServer(
		httpserver.NewConfigMust(),
		log,
		httpmiddleware.RequestID(),
		httpmiddleware.Looger(log),
		httpmiddleware.Panic(),
		httpmiddleware.Trace(),
	)
	httpServer.RegisterApiRouters(apiVersionRouter)
	if err := httpServer.Run(ctx); err != nil {
		log.Error("HTTP server run error:", zap.Error(err))
	}
}
