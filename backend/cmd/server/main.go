// ローカル実行用エントリポイント(インメモリアダプタ)。
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"kanban/internal/adapter/httpapi"
	"kanban/internal/adapter/memory"
	"kanban/internal/app"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	svc := app.NewTaskService(memory.NewTaskRepository())
	srv := &http.Server{
		Addr:              "127.0.0.1:" + port,
		Handler:           httpapi.NewHandler(svc),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("kanban backend listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
