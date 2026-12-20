package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	computeapi "go-bun-grpc-benchmark/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type computeServer struct {
	computeapi.UnimplementedComputeServer
}

func (computeServer) Square(_ context.Context, request *computeapi.SquareRequest) (*computeapi.SquareResponse, error) {
	value := request.GetValue()
	return &computeapi.SquareResponse{Result: value * value}, nil
}

func main() {
	// Use a configurable address; binding to :50051 makes the server reachable through Docker port publishing.
	address := os.Getenv("GRPC_ADDR")
	if address == "" {
		address = ":50051"
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		slog.Error("listen failed", "error", err)
		os.Exit(1)
	}

	// Create the gRPC server and register its standard health-check service.
	server := grpc.NewServer()
	healthServer := health.NewServer()
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(server, healthServer)
	computeapi.RegisterComputeServer(server, computeServer{})

	// Convert Ctrl+C or a termination signal into a context cancellation.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Serve in the background so main can also wait for a shutdown signal.
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve(listener)
	}()

	slog.Info("gRPC server listening", "address", listener.Addr().String())
	select {
	case <-ctx.Done():
		// Finish active RPCs before shutting down.
		server.GracefulStop()
	case err := <-serveErr:
		// Ignore errors that indicate the server or listener was intentionally stopped.
		if err != nil && !errors.Is(err, net.ErrClosed) && !errors.Is(err, grpc.ErrServerStopped) {
			slog.Error("gRPC server stopped", "error", err)
			os.Exit(1)
		}
	}
}
