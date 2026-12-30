package main

import (
	"log"
	"net/http"

	"github.com/gabbaserasyl123-dev/assignment2/internal/server"
	"github.com/gabbaserasyl123-dev/assignment2/internal/store"
)

func main() {
	st := store.NewStore[string, string]()
	srv := server.New(st)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", srv.Routes()))
}
