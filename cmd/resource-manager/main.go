package main

import (
	"flag"
	"net"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/yourusername/llmsched/internal/resourcemgr"
	pb "github.com/yourusername/llmsched/pkg/pb/api/v1"
	"github.com/yourusername/llmsched/pkg/config"
)

func main() {
	configPath := flag.String("config", "configs/resource-manager.yaml", "Path to config file")
	flag.Parse()

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Fatal("Failed to load config", zap.Error(err))
	}

	server, err := resourcemgr.NewServer(cfg, logger)
	if err != nil {
		logger.Fatal("Failed to create server", zap.Error(err))
	}
	defer server.Close()

	lis, err := net.Listen("tcp", cfg.GRPC.Listen)
	if err != nil {
		logger.Fatal("Failed to listen", zap.Error(err))
	}

	grpcServer := grpc.NewServer()
	pb.RegisterNodeServiceServer(grpcServer, server)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Info("Shutting down...")
		grpcServer.GracefulStop()
	}()

	logger.Info("Resource Manager started", zap.String("address", cfg.GRPC.Listen))
	if err := grpcServer.Serve(lis); err != nil {
		logger.Fatal("Failed to serve", zap.Error(err))
	}
}
