package main

import (
	"log"
	"net/http"
	"os"

	"tasknest/internal/db"
	"tasknest/internal/handlers"
	"tasknest/internal/middleware"
	"tasknest/internal/store"
)

func main() {
	dbPath := getEnv("TASKNEST_DB", "data/tasknest.db")
	uploadDir := getEnv("TASKNEST_UPLOAD_DIR", "data/uploads")
	addr := getEnv("TASKNEST_ADDR", ":8080")

	conn, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer conn.Close()

	users := &store.UserStore{DB: conn}
	sessions := &store.SessionStore{DB: conn}
	tasks := &store.TaskStore{DB: conn}
	attachments := &store.AttachmentStore{DB: conn}
	resets := &store.PasswordResetStore{DB: conn}

	authHandler := &handlers.AuthHandler{Users: users, Sessions: sessions}
	taskHandler := &handlers.TaskHandler{Tasks: tasks}
	attachmentHandler := &handlers.AttachmentHandler{Tasks: tasks, Attachments: attachments, UploadDir: uploadDir}
	resetHandler := &handlers.PasswordResetHandler{Users: users, Resets: resets}

	requireAuth := middleware.RequireAuth(sessions)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/register", authHandler.Register)
	mux.HandleFunc("POST /api/login", authHandler.Login)
	mux.HandleFunc("POST /api/logout", authHandler.Logout)
	mux.HandleFunc("POST /api/password-reset/request", resetHandler.RequestReset)
	mux.HandleFunc("POST /api/password-reset/confirm", resetHandler.ConfirmReset)

	mux.Handle("GET /api/tasks", requireAuth(http.HandlerFunc(taskHandler.List)))
	mux.Handle("POST /api/tasks", requireAuth(http.HandlerFunc(taskHandler.Create)))
	mux.Handle("GET /api/tasks/{id}", requireAuth(http.HandlerFunc(taskHandler.Get)))
	mux.Handle("PUT /api/tasks/{id}", requireAuth(http.HandlerFunc(taskHandler.Update)))
	mux.Handle("DELETE /api/tasks/{id}", requireAuth(http.HandlerFunc(taskHandler.Delete)))

	mux.Handle("POST /api/tasks/{id}/attachments", requireAuth(http.HandlerFunc(attachmentHandler.Upload)))
	mux.Handle("GET /api/attachments/{id}", requireAuth(http.HandlerFunc(attachmentHandler.Download)))

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	log.Printf("tasknest listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
