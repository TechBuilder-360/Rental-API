package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/samber/do/v2"

	"github.com/TechBuilder-360/Rental-API/cmd/api/route"
	"github.com/TechBuilder-360/Rental-API/cmd/api/runtime"
	"github.com/TechBuilder-360/Rental-API/ent"
	redis "github.com/TechBuilder-360/Rental-API/internal/cache"
	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/TechBuilder-360/Rental-API/middlewares"
	log "github.com/sirupsen/logrus"
)

func initLog() *log.Logger {
	l := log.New()
	l.SetFormatter(&log.JSONFormatter{})
	l.SetOutput(os.Stdout)
	l.SetLevel(log.InfoLevel)

	return l
}

func main() {
	l := initLog()
	config.LoadBaseConfiguration()
	cfg := config.Instance

	l.WithField("env", cfg.Environment).
		WithField("port", cfg.Port).
		Info("starting API server")

	// initialize Runtime Dependency
	runtime.InitializeDI()

	defer runtime.GetInjector().Shutdown()

	// register providers
	runtime.Register(runtime.GetInjector())

	// close database
	db := do.MustInvoke[*ent.Client](runtime.GetInjector())
	defer db.Close()

	// close redis database
	rdb := do.MustInvoke[*redis.Client](runtime.GetInjector())
	defer rdb.Close()

	// start server
	engine := do.MustInvoke[*gin.Engine](runtime.GetInjector())
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Port),
		Handler: engine,
	}

	// initialaze Middlewares
	middlewares.InitializeMiddleWares(runtime.GetInjector())

	// initialize routes
	route.InitializeRoutes(engine)

	// Start server in goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	l.Info("Server started")

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	<-quit

	l.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	l.Info("Server exiting")
}
