package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Handler struct {
	repo *UserRepo
}

func NewHandler(r *UserRepo) *Handler { return &Handler{repo: r} }

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var d map[string]string
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		http.Error(w, "bad request", 400)
		return
	}
	if err := h.repo.Create(d["user"], d["pass"]); err != nil {
		http.Error(w, "error creating user", 500)
		log.Println("Register error:", err)
		return
	}
	log.Println("Registered user:", d["user"])
	w.Write([]byte("ok"))
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var d map[string]string
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		http.Error(w, "bad request", 400)
		return
	}
	ok, err := h.repo.Validate(d["user"], d["pass"])
	if err != nil {
		http.Error(w, "server error", 500)
		log.Println("Login error:", err)
		return
	}
	if !ok {
		http.Error(w, "unauthorized", 401)
		log.Println("Failed login attempt for:", d["user"])
		return
	}
	log.Println("User logged in:", d["user"])
	w.Write([]byte("ok"))
}
