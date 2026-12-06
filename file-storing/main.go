package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func saveFile(data []byte) (string, error) {
	file, err := os.CreateTemp(".", "upload-*")
	if err != nil {
		return "", err
	}
	defer file.Close()
	_, err = file.Write(data)
	if err != nil {
		return "", err
	}
	return filepath.Base(file.Name()), nil
}

func checkID(id string) bool {
	if len(id) < 8 || id[:7] != "upload-" {
		return false
	}
	numbers := id[7:]
	for _, symb := range numbers {
		if symb > '9' || symb < '0' {
			return false
		}
	}
	return true
}

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	http.HandleFunc("POST /files", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "не удалось прочитать запрос", http.StatusBadRequest)
			return
		}
		name, err := saveFile(body)
		if err != nil {
			http.Error(w, "не удалось сохранить файл", http.StatusInternalServerError)
			return
		}
		w.Write([]byte(name))
	})

	http.HandleFunc("GET /files/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !checkID(id) {
			http.Error(w, "некорректное имя файла", http.StatusBadRequest)
			return
		}

		body, err := os.ReadFile(id)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				http.Error(w, "файл не найден", http.StatusNotFound)
				return
			}
			http.Error(w, "не удалось прочитать файл", http.StatusInternalServerError)
			return
		}

		w.Write(body)
	})
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
}
