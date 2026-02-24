package main

import (
	"io"

	"github.com/google/uuid"
)

type FileService struct {
	fr *FileRepo
	st *LocalStorage
}

func NewFileService(fr *FileRepo, st *LocalStorage) *FileService {
	return &FileService{fr, st}
}

func (s *FileService) Save(uid string, r io.Reader, name string, size int64) (string, error) {
	id := uuid.New().String()
	path := "./data/" + id
	if err := s.st.Save(path, r); err != nil {
		return "", err
	}

	// Логування і запис в БД через FileRepo
	if err := s.fr.SaveFile(uid, name, r); err != nil {
		return "", err
	}

	return id, nil
}

func (s *FileService) Delete(uid, id string) error {
	if err := s.fr.DeleteFile(uid, id); err != nil {
		return err
	}
	return nil
}
