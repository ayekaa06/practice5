package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type Handler struct {
	repo *Repository
}

func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))

	name := r.URL.Query().Get("name")
	email := r.URL.Query().Get("email")
	gender := r.URL.Query().Get("gender")
	orderBy := r.URL.Query().Get("order_by")

	if page == 0 {
		page = 1
	}

	if pageSize == 0 {
		pageSize = 5
	}

	result, _ := h.repo.GetPaginatedUsers(page, pageSize, name, email, gender, orderBy)

	json.NewEncoder(w).Encode(result)
}

func (h *Handler) GetCommonFriends(w http.ResponseWriter, r *http.Request) {

	u1, _ := strconv.Atoi(r.URL.Query().Get("user1"))
	u2, _ := strconv.Atoi(r.URL.Query().Get("user2"))

	users, _ := h.repo.GetCommonFriends(u1, u2)

	json.NewEncoder(w).Encode(users)
}
