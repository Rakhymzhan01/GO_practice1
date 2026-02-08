package main

import (
	"awesomeProject/internal/handlers"
	"awesomeProject/internal/middleware"
	"awesomeProject/internal/storage"
	"context"

	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	store := storage.NewTaskStore()
	taskHandler := handlers.NewTaskHandler(store)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("id") != "" {
			taskHandler.GetTask(w, r)
		} else {
			taskHandler.GetAllTasks(w, r)
		}
	})
	mux.HandleFunc("POST /tasks", taskHandler.CreateTask)
	mux.HandleFunc("PATCH /tasks", taskHandler.UpdateTask)

	stack := middleware.LoggingMiddleware(middleware.AuthMiddleware(mux))

	server := &http.Server{
		Addr:    ":8080",
		Handler: stack,
	}

	go func() {
		log.Println("Listening on port 8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server err: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}
	log.Println("Server exiting")
}
