package main

import (
	"context"
	"fmt"
	"github.com/hoangviet99/vp-management-be/models"
	"google.golang.org/grpc"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hoangviet99/vp-management-be/middleware"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

	"github.com/gin-gonic/gin"
	"github.com/hoangviet99/vp-management-be/contexts"
	"github.com/hoangviet99/vp-management-be/routes"
)

const (
	shutdownTimeout    = 5 * time.Second
	serviceContextTime = 30 * time.Second
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), serviceContextTime)
	defer cancel()

	serviceCtx := contexts.NewServiceContext(ctx)

	// Disable foreign key constraint
	serviceCtx.DB.DisableForeignKeyConstraintWhenMigrating = true
	//Auto migrate the schema
	var err = serviceCtx.DB.AutoMigrate(
		// Migrate model here
		models.Department{},
	)
	if err != nil {
		serviceCtx.Logger.Panic(err.Error())
	} else {
		serviceCtx.Logger.Info("Server AutoMigrated")
	}

	httpServer := setupHttpServer(serviceCtx)

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serviceCtx.Logger.Panic(err.Error())
		}

		serviceCtx.Logger.Info("Server started on port " + serviceCtx.Config.Server.Port)
	}()

	// Start gRPC request
	go func() {
		err2 := startGRPC(serviceCtx)
		if err2 != nil {
			serviceCtx.Logger.Panic(err2.Error())
		} else {
			serviceCtx.Logger.Info("Starting gRPC server on port " + serviceCtx.Config.Server.GRPCPort)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	serviceCtx.Logger.Info("Shutting down server...")

	// Shutdown with timeout
	ctx, cancel = context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		serviceCtx.Logger.Fatal("Server forced to shutdown:", zap.Error(err))
	}

	serviceCtx.Logger.Info("Server exiting")
}

func setupHttpServer(serviceCtx *contexts.ServiceContext) *http.Server {
	r := gin.Default()
	r.Use(gin.Recovery())
	//docs.SwaggerInfo.BasePath = ""

	// Setup routes
	routes.SetupHealthRoutes(r)

	r.Use(middleware.Recovery())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	routes.SetupRoutes(r, serviceCtx)

	return &http.Server{
		Addr:    ":" + serviceCtx.Config.Server.Port,
		Handler: r,
	}
}

func startGRPC(serviceCtx *contexts.ServiceContext) error {
	lis, err := net.Listen("tcp", ":"+serviceCtx.Config.Server.GRPCPort)
	if err != nil {
		fmt.Println("GRPC error")
		return err
	}
	grpcServer := grpc.NewServer()
	// Register new gRPC service here

	fmt.Println("Starting gRPC server... port: ", serviceCtx.Config.Server.GRPCPort)
	return grpcServer.Serve(lis)
}
