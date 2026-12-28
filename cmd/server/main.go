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
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer stop()

	manager := server.NewRoomManager(ctx)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", manager.HandleWebSocket)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK\n"))
	})

	mux.Handle(
		"GET /",
		http.FileServer(http.Dir("bin/web")),
	)

	httpServer := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,

		BaseContext: func(net.Listener) context.Context {
			return ctx
		},
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf(
			"Monkey Business server listening on %s",
			httpServer.Addr,
		)

		serverErrors <- httpServer.ListenAndServe()
	}()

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

	log.Println("Monkey Business server stopped")
}
