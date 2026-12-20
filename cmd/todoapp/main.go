package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	pool "github.com/elmir-52/golang-todoapp/internal/core/repository/postgres/pool/pgx"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/middleware"
	httpserver "github.com/elmir-52/golang-todoapp/internal/core/transport/http/server"
	usersrepo "github.com/elmir-52/golang-todoapp/internal/features/users/repository/postgres"
	userssvc "github.com/elmir-52/golang-todoapp/internal/features/users/service"
	httpusers "github.com/elmir-52/golang-todoapp/internal/features/users/transport/http"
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

	log.Debug("initialization postgres connection pool")
	pool, err := pool.NewPool(ctx, pool.NewConfigMust())
	if err != nil {
		log.Fatal("failed to init postgres connection pool", zap.Error(err))
	}
	defer pool.Close()

	log.Debug("initialization feature", zap.String("feature", "users"))
	usersRepository := usersrepo.NewUsersRepository(pool)
	usersService := userssvc.NewUsersService(usersRepository)
	usersHTTPHandler := httpusers.NewUsersHTTPHandler(usersService)

	log.Debug("initialization HTTP server")
	httpServer := httpserver.NewHTTPServer(
		httpserver.NewConfigMust(),
		log,
		middleware.RequestID(),
		middleware.Looger(log),
		middleware.Trace(),
		middleware.Panic(),
	)

	apiVersionRouter := httpserver.NewApiVersionRouter(httpserver.ApiVersion1)
	apiVersionRouter.RegisterRoutes(usersHTTPHandler.Routes()...)

	/*
		Example of usage Middleware on Router

		apiVersionRouterV2 := httpserver.NewApiVersionRouter(httpserver.ApiVersion2, middleware.Dummy("hello v2"))
		apiVersionRouterV2.RegisterRoutes(usersHTTPHandler.Routes()...)
	*/

	httpServer.RegisterApiRouters(apiVersionRouter)

	if err := httpServer.Run(ctx); err != nil {
		log.Error("HTTP server run error:", zap.Error(err))
	}
}
