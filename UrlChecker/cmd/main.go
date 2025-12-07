package main

import (
	"UrlChecker/internal/server"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

// SWAGGER REGISTRATION
// @title           URL Checker publiv API
// @version         1.0
// @description     API for checking URL availability and getting reports.
// @host            localhost:8080
// @BasePath        /
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	srv := server.NewServer(ctx, cancel)
	go srv.Start()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-stop:
		log.Println("Shutdown initiated by user...")
	case <-ctx.Done():
		log.Println("Shutdown initiated by internal error...")
	}

	if cancel != nil {
		cancel()
	}

	if err := srv.Stop(); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	log.Println("Server stopped gracefully.")
}
