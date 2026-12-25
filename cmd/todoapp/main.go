package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/elmir-52/golang-todoapp/internal/core/config"
	"github.com/elmir-52/golang-todoapp/internal/core/logger"
	pool "github.com/elmir-52/golang-todoapp/internal/core/repository/postgres/pool/pgx"
	"github.com/elmir-52/golang-todoapp/internal/core/transport/http/middleware"
	httpserver "github.com/elmir-52/golang-todoapp/internal/core/transport/http/server"
	statisticsrepo "github.com/elmir-52/golang-todoapp/internal/features/statistics/repository/postgres"
	statisticssvc "github.com/elmir-52/golang-todoapp/internal/features/statistics/service"
	statisticshttp "github.com/elmir-52/golang-todoapp/internal/features/statistics/transport/http"
	tasksrepo "github.com/elmir-52/golang-todoapp/internal/features/tasks/repository/postgres"
	taskssvc "github.com/elmir-52/golang-todoapp/internal/features/tasks/service"
	taskshttp "github.com/elmir-52/golang-todoapp/internal/features/tasks/transport/http"
	usersrepo "github.com/elmir-52/golang-todoapp/internal/features/users/repository/postgres"
	userssvc "github.com/elmir-52/golang-todoapp/internal/features/users/service"
	usershttp "github.com/elmir-52/golang-todoapp/internal/features/users/transport/http"
	"go.uber.org/zap"
)

func main() {
	cfg := config.NewConfigMust()
	time.Local = cfg.TimeZone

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

	log.Debug("application time zone", zap.Any("time_zone", time.Local))

	log.Debug("initialization feature", zap.String("feature", "users"))
	usersRepository := usersrepo.NewUsersRepository(pool)
	usersService := userssvc.NewUsersService(usersRepository)
	usersHTTPHandler := usershttp.NewUsersHTTPHandler(usersService)

	log.Debug("initialization feature", zap.String("feature", "tasks"))
	tasksRepository := tasksrepo.NewTasksRepository(pool)
	tasksService := taskssvc.NewTasksService(tasksRepository)
	tasksHTTPHandler := taskshttp.NewTasksHTTPHandler(tasksService)

	log.Debug("initialization feature", zap.String("feature", "statistics"))
	statisticsRepository := statisticsrepo.NewStatisticsRepository(pool)
	statisticsService := statisticssvc.NewStatisticsService(statisticsRepository)
	statisticsHTTPHandler := statisticshttp.NewStatisticsHTTPHandler(statisticsService)

	log.Debug("initialization HTTP server")
	httpServer := httpserver.NewHTTPServer(
		httpserver.NewConfigMust(),
		log,
		middleware.RequestID(),
		middleware.Logger(log),
		middleware.Trace(),
		middleware.Panic(),
	)

	apiVersionRouterV1 := httpserver.NewApiVersionRouter(httpserver.ApiVersion1)
	apiVersionRouterV1.RegisterRoutes(usersHTTPHandler.Routes()...)
	apiVersionRouterV1.RegisterRoutes(tasksHTTPHandler.Routes()...)
	apiVersionRouterV1.RegisterRoutes(statisticsHTTPHandler.Routes()...)

	/*
		Example of usage Middleware on Router

		apiVersionRouterV2 := httpserver.NewApiVersionRouter(httpserver.ApiVersion2, middleware.Dummy("hello v2"))
		apiVersionRouterV2.RegisterRoutes(usersHTTPHandler.Routes()...)
	*/

	httpServer.RegisterApiRouters(apiVersionRouterV1)

	if err := httpServer.Run(ctx); err != nil {
		log.Error("HTTP server run error:", zap.Error(err))
	}
}
