package main

import (
	"database/sql"
	"io"
	"log"
	"os"
)

type FileRepo struct{ db *sql.DB }

func NewFileRepo(db *sql.DB) *FileRepo { return &FileRepo{db: db} }

func (r *FileRepo) SaveFile(username, filename string, data io.Reader) error {
	path := "./data/" + filename
	os.MkdirAll("./data", 0755)

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	n, err := io.Copy(f, data)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(
		"INSERT INTO operations(user_id, action, entity_id) VALUES((SELECT id FROM users WHERE username=$1), 'UPLOAD', $2)",
		username, filename,
	)
	if err != nil {
		log.Println("DB log error:", err)
	}

	// Лог в stdout
	log.Printf("User %s uploaded file %s (%d bytes)\n", username, filename, n)
	return nil
}

func (r *FileRepo) DeleteFile(username, filename string) error {
	path := "./data/" + filename
	if err := os.Remove(path); err != nil {
		return err
	}

	_, err := r.db.Exec(
		"INSERT INTO operations(user_id, action, entity_id) VALUES((SELECT id FROM users WHERE username=$1), 'DELETE', $2)",
		username, filename,
	)
	if err != nil {
		log.Println("DB log error:", err)
	}

	log.Printf("User %s deleted file %s\n", username, filename)
	return nil
}

func (r *FileRepo) ValidateUser(username, password string) (bool, error) {
	var id string
	err := r.db.QueryRow("SELECT id FROM users WHERE username=$1 AND password=$2", username, password).Scan(&id)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}
