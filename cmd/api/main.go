package main

import (
	"net/http"
	"mgr/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
	"mgr/internal/handlers/tasks"
)

type Server struct {
	DB *pgxpool.Pool
}

func main() {
	dbConn, err := database.Connect()
	if err != nil {
		panic(err)
	}

	srv := &tasks.Server{DB: dbConn}

http.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        srv.GetTasks(w, r) 
    case http.MethodPost:
        srv.CreateTask(w, r) 
    default:
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
})

	http.ListenAndServe(":8080", nil)
}