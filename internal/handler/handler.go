package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"practice5/internal/model"
	"practice5/internal/repository"
)

type Handler struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Handler {
	return &Handler{repo: repo}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// GET /users?page=1&page_size=10&order_by=name&order_dir=asc
//           &id=5&name=ali&email=@kbtu&gender=male&birth_date=2000-01-01
//           &show_deleted=true
func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	page := queryInt(q.Get("page"), 1)
	pageSize := queryInt(q.Get("page_size"), 10)
	if page < 1 { page = 1 }
	if pageSize < 1 || pageSize > 100 { pageSize = 10 }

	p := model.FilterParams{
		OrderBy:     q.Get("order_by"),
		OrderDir:    q.Get("order_dir"),
		Page:        page,
		PageSize:    pageSize,
		ShowDeleted: strings.ToLower(q.Get("show_deleted")) == "true",
	}

	if v := q.Get("id"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			writeError(w, http.StatusBadRequest, "id must be integer")
			return
		}
		p.ID = &n
	}
	if v := q.Get("name"); v != "" { p.Name = &v }
	if v := q.Get("email"); v != "" { p.Email = &v }
	if v := q.Get("gender"); v != "" { p.Gender = &v }

	resp, err := h.repo.GetPaginatedUsers(p)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// GET /users/common-friends?user1=1&user2=2
func (h *Handler) GetCommonFriends(w http.ResponseWriter, r *http.Request) {
	u1, err1 := strconv.Atoi(r.URL.Query().Get("user1"))
	u2, err2 := strconv.Atoi(r.URL.Query().Get("user2"))
	if err1 != nil || err2 != nil {
		writeError(w, http.StatusBadRequest, "user1 and user2 must be integers")
		return
	}
	if u1 == u2 {
		writeError(w, http.StatusBadRequest, "user1 and user2 must be different")
		return
	}

	friends, err := h.repo.GetCommonFriends(u1, u2)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user1":          u1,
		"user2":          u2,
		"common_friends": friends,
		"count":          len(friends),
	})
}

// GET /users/recommendations?user_id=1
func (h *Handler) GetRecommendations(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.URL.Query().Get("user_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "user_id must be integer")
		return
	}

	recs, err := h.repo.GetFriendRecommendations(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user_id":         userID,
		"recommendations": recs,
		"count":           len(recs),
	})
}

// DELETE /users/{id} — soft delete
func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	// path: /users/5
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 2 {
		writeError(w, http.StatusBadRequest, "missing user id in path")
		return
	}
	userID, err := strconv.Atoi(parts[1])
	if err != nil {
		writeError(w, http.StatusBadRequest, "user id must be integer")
		return
	}

	if err := h.repo.SoftDelete(userID); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "user soft-deleted"})
}

func queryInt(s string, def int) int {
	if s == "" { return def }
	n, err := strconv.Atoi(s)
	if err != nil { return def }
	return n
}
