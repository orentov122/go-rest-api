package users

import (
	"encoding/json"
	"mgr/internal/models"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	DB *pgxpool.Pool
}
 
func (s *Server) GetUsers(w http.ResponseWriter, r *http.Request) {
  query := "SELECT id,username,email,created_at,updated_at FROM users"
  rows,err := s.DB.Query(r.Context(),query)
  if err != nil {
   http.Error(w, "Ошибка запроса к базе данных", http.StatusInternalServerError)
   return
  }
  defer rows.Close()

  var users []models.User

  for rows.Next() {
	var u models.User
	err := rows.Scan(&u.ID, &u.Username,&u.Email,&u.CreatedAt,&u.UpdatedAt)
	if err != nil {
		http.Error(w, "Ошибка обработки данных", http.StatusInternalServerError)
		return
	}
	users = append(users,u)
  }
  if err := rows.Err(); err != nil {
	http.Error(w, "Ошибка чтения строк", http.StatusInternalServerError)
		return
  }
  	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var 
}