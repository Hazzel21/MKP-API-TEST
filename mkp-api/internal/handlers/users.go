// internal/handlers/users.go
package handlers

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"

	"github.com/nicolas/mkp-api/internal/models"
	"github.com/nicolas/mkp-api/internal/validation"
)

type UsersHandler struct {
	DB *sql.DB
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func (h *UsersHandler) Create(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if err := validation.NotEmptyBody(body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	var req struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "body tidak valid"})
		return
	}
	if err := validation.ValidateStringLen(req.Name, 2, 100); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name: " + err.Error()})
		return
	}
	if err := validation.ValidateEmail(req.Email); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "email: " + err.Error()})
		return
	}

	// Raw query insert
	q := `INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id`
	var id int
	if err := h.DB.QueryRow(q, req.Name, req.Email).Scan(&id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, models.User{ID: id, Name: req.Name, Email: req.Email})
}

func (h *UsersHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`SELECT id, name, email FROM users ORDER BY id`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		users = append(users, u)
	}
	writeJSON(w, http.StatusOK, users)
}

func (h *UsersHandler) Detail(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if err := validation.NotEmptyBody(body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var req struct{ ID int `json:"id"` }
	if err := json.Unmarshal(body, &req); err != nil || req.ID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID wajib di body"})
		return
	}
	var u models.User
	err := h.DB.QueryRow(`SELECT id, name, email FROM users WHERE id=$1`, req.ID).Scan(&u.ID, &u.Name, &u.Email)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user tidak ditemukan"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (h *UsersHandler) Update(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if err := validation.NotEmptyBody(body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var req struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.Unmarshal(body, &req); err != nil || req.ID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID wajib di body"})
		return
	}
	if req.Name != "" {
		if err := validation.ValidateStringLen(req.Name, 2, 100); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name: " + err.Error()})
			return
		}
	}
	if req.Email != "" {
		if err := validation.ValidateEmail(req.Email); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "email: " + err.Error()})
			return
		}
	}

	q := `UPDATE users SET name=COALESCE(NULLIF($2,''),name), email=COALESCE(NULLIF($3,''),email) WHERE id=$1`
	res, err := h.DB.Exec(q, req.ID, req.Name, req.Email)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user tidak ditemukan"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "updated"})
}

func (h *UsersHandler) Delete(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if err := validation.NotEmptyBody(body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	var req struct{ ID int `json:"id"` }
	if err := json.Unmarshal(body, &req); err != nil || req.ID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID wajib di body"})
		return
	}
	res, err := h.DB.Exec(`DELETE FROM users WHERE id=$1`, req.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user tidak ditemukan"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}