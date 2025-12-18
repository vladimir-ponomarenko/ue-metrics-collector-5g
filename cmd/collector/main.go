package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"ue-metrics-collector-5g/internal/ingest"
	"ue-metrics-collector-5g/internal/processor"
	"ue-metrics-collector-5g/internal/repository"
	"ue-metrics-collector-5g/internal/server"
)

// main initializes and starts the OAI 5G UE metrics collector.
// It sets up the ingestion, processing, storage, and serving layers.
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// TODO: move to config file
	const (
		socketPath  = "/tmp/oai_ue_telemetry.sock"
		httpPort    = "8080"
		aggWindow   = 1 * time.Second // Aggregation every second
		historySize = 300             // 5 minutes history
	)

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	repo := repository.NewInMemoryStore(historySize)
	agg, broadcastChan := processor.NewAggregator(aggWindow, repo)
	reader := ingest.NewUDSReader(socketPath, logger)
	srv := server.NewServer(httpPort, repo, broadcastChan, logger)
	logger.Info("Starting services...")

	if err := reader.Start(ctx, &wg); err != nil {
		logger.Error("Failed to start reader", "err", err)
		os.Exit(1)
	}

	agg.Run(ctx, reader.Out(), &wg)
	srv.Start(ctx, &wg)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("Shutting down...")
	cancel()
	wg.Wait()
	logger.Info("Stopped")
}
