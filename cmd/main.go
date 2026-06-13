package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourusername/api-gateway/internal/config"
	"github.com/yourusername/api-gateway/internal/proxy"
	"github.com/yourusername/api-gateway/internal/router"
	"github.com/yourusername/api-gateway/internal/server"
)

func main() {
	configPath := envOr("CONFIG_PATH", "config/routes.yaml")

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("[main] failed to load config: %v", err)
	}

	r, err := router.New(cfg)
	if err != nil {
		log.Fatalf("[main] failed to build router: %v", err)
	}

	log.Println("[main] routing table loaded:")
	for pattern, target := range r.Table() {
		log.Printf("         %s  →  %s", pattern, target)
	}

	p := proxy.New()

	addr := envOr("GATEWAY_ADDR", ":8080")
	srv := server.New(addr, r, p)

	errCh := make(chan error, 1)
	go func() {
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		log.Printf("[main] received signal %s — initiating shutdown", sig)
	case err := <-errCh:
		log.Fatalf("[main] server error: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[main] forced shutdown: %v", err)
	}

	log.Println("[main] gateway stopped cleanly")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
