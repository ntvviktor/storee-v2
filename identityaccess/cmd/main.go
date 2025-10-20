package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	log "github.com/sirupsen/logrus"
	"storee.com/e-commerce/internal/config"
	"storee.com/e-commerce/internal/utils"
)

func main() {
	fmt.Println("Starting server...")
	if err := run(); err != nil {
		log.Errorf("server exited abnormally: %v", err)
		os.Exit(1)
	}
}

func run() error {
	log.SetFormatter(&log.TextFormatter{FullTimestamp: true, DisableTimestamp: false})

	cfg, err := config.InitConfig("./configs/apiserver/config.local.yaml")
	if err != nil {
		log.Fatal("error loading server config")
		return err
	}
	fmt.Println("cfg", cfg)
	log.Infof("cfg: %s", utils.MarshallFastYaml(cfg))

	sys, err := NewSystem(cfg)
	if err != nil {
		return err
	}

	defer func(db *sql.DB) {
		if err := db.Close(); err != nil {
			log.Errorf("db close failed: %v", err)
		}
	}(sys.Db())

	// Start outbox processor in background if enabled
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if cfg.OutboxConfig.Enabled {
		log.Info("starting outbox processor...")
		go sys.OutboxProcessor().Start(ctx)
	}

	// Setup graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start server in goroutine
	go func() {
		log.Infof("Server starting on :8080")
		if err := sys.Router().Run(":8080"); err != nil {
			log.Errorf("server error: %v", err)
			quit <- syscall.SIGTERM
		}
	}()

	// Wait for shutdown signal
	sig := <-quit
	log.Infof("received signal %v, shutting down gracefully...", sig)

	// Cancel context to stop outbox processor
	cancel()
	log.Info("outbox processor stopped")

	return nil
}
