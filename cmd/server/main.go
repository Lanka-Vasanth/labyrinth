package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Lanka-Vasanth/labyrinth/internal/server"
	"github.com/Lanka-Vasanth/labyrinth/internal/world/generation"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer stop()

	cfg := generation.DefaultConfig()
	cfg.PlayerCount = 2

	match, err := server.NewMatch(cfg)
	if err != nil {
		log.Fatal(err)
	}

	matchDone := make(chan struct{})

	go func() {
		defer close(matchDone)
		match.Run(ctx)
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", match.HandleWebSocket)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK\n"))
	})

	mux.Handle(
		"GET /",
		http.FileServer(http.Dir("bin/web")),
	)

	httpServer := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,

		BaseContext: func(net.Listener) context.Context {
			return ctx
		},
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf(
			"Labyrinth server listening on %s",
			httpServer.Addr,
		)

		serverErrors <- httpServer.ListenAndServe()
	}()

	log.Printf(
		"Match initialized: seed = %d, players = %d",
		cfg.Seed,
		cfg.PlayerCount,
	)

	select {
	case <-ctx.Done():
		log.Println("Shutdown requested")
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server error: %v", err)
		}
	}

	stop()

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	<-matchDone

	log.Println("Labyrinth server stopped")
}
