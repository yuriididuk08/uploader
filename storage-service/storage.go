package main

import (
	"io"
	"os"
)

type LocalStorage struct{}

func (l *LocalStorage) Save(path string, r io.Reader) error {
	os.MkdirAll("./data", 0755)
	f, _ := os.Create(path)
	defer f.Close()
	_, err := io.Copy(f, r)
	return err
}
func (l *LocalStorage) Delete(path string) error {
	return os.Remove(path)
}
