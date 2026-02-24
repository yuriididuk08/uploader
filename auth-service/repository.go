package main

import "database/sql"

type UserRepo struct{ db *sql.DB }

func NewUserRepo(db *sql.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(username, password string) error {
	_, err := r.db.Exec("INSERT INTO users(username,password) VALUES($1,$2)", username, password)
	return err
}

func (r *UserRepo) Validate(username, password string) (bool, error) {
	var id string
	err := r.db.QueryRow("SELECT id FROM users WHERE username=$1 AND password=$2", username, password).Scan(&id)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}
