package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

type Handler struct {
	repo *FileRepo
}

func NewHandler(r *FileRepo) *Handler { return &Handler{repo: r} }

// Upload обробляє завантаження файлу (≤200kb) і логування в stdout
func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	user := r.FormValue("user")
	pass := r.FormValue("pass")

	ok, _ := h.repo.ValidateUser(user, pass)
	if !ok {
		log.Printf("Unauthorized login attempt: user=%s\n", user)
		http.Error(w, "unauthorized", 401)
		return
	}

	// Обмеження розміру тіла HTTP до 200 KB
	r.Body = http.MaxBytesReader(w, r.Body, 200*1024)
	file, header, err := r.FormFile("file")
	if err != nil {
		log.Printf("Bad request for user=%s: %v\n", user, err)
		http.Error(w, "bad request", 400)
		return
	}
	defer file.Close()

	// Читаємо файл в буфер з перевіркою розміру
	buf := make([]byte, 200*1024+1) // +1 щоб перевірити перевищення
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		log.Printf("Server error reading file for user=%s: %v\n", user, err)
		http.Error(w, "server error", 500)
		return
	}

	if n > 200*1024 {
		log.Printf("User %s attempted to upload too large file: %s (%d bytes)\n", user, header.Filename, n)
		http.Error(w, "file too large", 400)
		return
	}

	// Передаємо тільки дійсні дані у SaveFile
	data := io.NopCloser(io.LimitReader(io.MultiReader(
		io.NopCloser(io.LimitReader(io.NewSectionReader(file, 0, int64(n)), int64(n))),
		file,
	), int64(n)))

	if err := h.repo.SaveFile(user, header.Filename, data); err != nil {
		log.Printf("Server error saving file for user=%s: %v\n", user, err)
		http.Error(w, "server error", 500)
		return
	}

	log.Printf("User %s uploaded file: %s (%d bytes)\n", user, header.Filename, n)
	fmt.Fprintf(w, "uploaded: %s", header.Filename)
}

// Delete видаляє файл і логування
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	user := r.FormValue("user")
	pass := r.FormValue("pass")
	filename := r.FormValue("file")

	ok, _ := h.repo.ValidateUser(user, pass)
	if !ok {
		log.Printf("Unauthorized delete attempt: user=%s, file=%s\n", user, filename)
		http.Error(w, "unauthorized", 401)
		return
	}

	if err := h.repo.DeleteFile(user, filename); err != nil {
		log.Printf("File delete error: user=%s, file=%s, err=%v\n", user, filename, err)
		http.Error(w, "file not found", 404)
		return
	}

	log.Printf("User %s deleted file: %s\n", user, filename)
	fmt.Fprintf(w, "deleted: %s", filename)
}
