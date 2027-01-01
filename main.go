package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gabbaserasyl123-dev/assignment2/internal/server"
	"github.com/gabbaserasyl123-dev/assignment2/internal/store"
	"github.com/gabbaserasyl123-dev/assignment2/internal/worker"
)

func main() {
	st := store.NewStore[string, string]()
	srv := server.New(st)

	stop := make(chan struct{})
	done := make(chan struct{})
	go worker.Run(5*time.Second, srv.Stats, stop, done)

	httpServer := &http.Server{Addr: ":8080", Handler: srv.Routes()}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		log.Println("listening on :8080")
		if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down")
	close(stop)

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Println("shutdown:", err)
	}

	<-done
	log.Println("server stopped")
}
