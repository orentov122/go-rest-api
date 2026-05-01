package tasks

import (
	"encoding/json"
	"mgr/internal/models"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	DB *pgxpool.Pool
}

func (s *Server) GetTasks(w http.ResponseWriter, r *http.Request) {
	query := "SELECT id, title, description, completed, created_at, updated_at FROM tasks"

	rows, err := s.DB.Query(r.Context(), query)
	if err != nil {
		http.Error(w, "Ошибка запроса к базе данных", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var tasks []models.Task

	for rows.Next() {
		var t models.Task
		err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			http.Error(w, "Ошибка обработки данных", http.StatusInternalServerError)
			return
		}
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Ошибка чтения строк", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}
func (s *Server) CreateTask(w http.ResponseWriter, r *http.Request) {
	var input models.CreateTaskInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	query := "INSERT INTO tasks (title, description) VALUES ($1, $2)"

	_, err := s.DB.Exec(r.Context(), query,input.Title,input.Description)
	if err != nil {
        http.Error(w, "Ошибка записи в базу", http.StatusInternalServerError)
        return
    }
	w.WriteHeader(http.StatusCreated)
}
func (s *Server) GetTaskByID(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")
    
    query := "SELECT id, title, description, completed, created_at, updated_at FROM tasks WHERE id = $1"
    
    var t models.Task
    err := s.DB.QueryRow(r.Context(), query, id).Scan(
        &t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt, &t.UpdatedAt,
    )
    
    if err != nil {
        if err.Error() == "no rows in result set" {
            http.Error(w, "Task not found", http.StatusNotFound)
            return
        }
        http.Error(w, "Ошибка запроса к БД", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(t)
}