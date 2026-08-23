package main

import (
	"context"
	"embed"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/eryajf/xirang/routes"
)

//go:embed ui/dist ui/component-manifest.json
var webFS embed.FS

func main() {
	app, err := routes.NewApplication(webFS)
	if err != nil {
		log.Fatalf("initialize XiRang: %v", err)
	}
	defer func() {
		if err := app.Close(); err != nil {
			log.Printf("close database: %v", err)
		}
	}()
	server := &http.Server{
		Addr:              app.Address(),
		Handler:           app.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		log.Printf("XiRang is listening on http://%s", app.Address())
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve XiRang: %v", err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
