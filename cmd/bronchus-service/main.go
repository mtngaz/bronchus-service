package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bronchus-service/internal/app"
)

func main() {
	port := flag.Int("port", 8080, "port to listen on")
	flag.Parse()

	application, err := app.New(*port)
	if err != nil {
		log.Fatalf("create app: %v", err)
	}
	defer application.Close()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- application.Run()
	}()

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErr:
		if err != nil {
			log.Fatalf("run app: %v", err)
		}
		return
	case <-signalCtx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := application.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown app: %v", err)
	}

	if err := <-serverErr; err != nil && !errors.Is(err, context.Canceled) {
		log.Fatalf("run app: %v", err)
	}
}
