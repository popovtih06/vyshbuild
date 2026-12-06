package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type idAssignmentJSON struct {
	Assignment_id string `json:"assignment_id"`
}

type Submission struct {
	FileID       string    `json:"file_id"`
	StudentID    string    `json:"student_id"`
	AssignmentID string    `json:"assignment_id"`
	SubmittedAt  time.Time `json:"submitted_at"`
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
	client := http.Client{Timeout: 5 * time.Second}
	storeURL := os.Getenv("STORE_URL")
	if storeURL == "" {
		storeURL = "http://localhost:8080"
	}

	analysisURL := os.Getenv("ANALYSIS_URL")
	if analysisURL == "" {
		analysisURL = "http://localhost:8081"
	}

	http.HandleFunc("GET /assignments/{id}/reports", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		resp, err := client.Get(analysisURL + "/assignments/" + id + "/reports")
		if err != nil {
			http.Error(w, "анализатор недоступен", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			http.Error(w, "анализатор недоступен", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.WriteHeader(resp.StatusCode)
		w.Write(body)
	})

	http.HandleFunc("POST /submissions", func(w http.ResponseWriter, r *http.Request) {
		file, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "некорректное имя файла", http.StatusBadRequest)
			return
		}
		defer file.Close()
		studentID := r.FormValue("student_id")
		if len(studentID) == 0 {
			http.Error(w, "некорректный запрос: пустое student_id", http.StatusBadRequest)
			return
		}

		assignment_id := r.FormValue("assignment_id")
		if len(assignment_id) == 0 {
			http.Error(w, "некорректный запрос: пустое assignment_id", http.StatusBadRequest)
			return
		}

		resp, err := client.Post(storeURL+"/files", "application/octet-stream", file)
		if err != nil {
			http.Error(w, "хранилище недоступно", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			http.Error(w, "хранилище недоступно", http.StatusBadGateway)
			return
		}

		if resp.StatusCode != http.StatusOK {
			w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
			w.WriteHeader(resp.StatusCode)
			w.Write(body)
			return
		}

		var idAssignment idAssignmentJSON
		idAssignment.Assignment_id = assignment_id
		jsonID, err := json.Marshal(idAssignment)
		if err != nil {
			http.Error(w, "не удалось преобразовать структуру в JSON", http.StatusInternalServerError)
			return
		}
		reader := bytes.NewReader(jsonID)
		fileID := string(body)

		if !checkID(fileID) {
			http.Error(w, "не удалось получить fileID", http.StatusInternalServerError)
			return
		}
		submission := Submission{FileID: fileID, StudentID: studentID, AssignmentID: assignment_id, SubmittedAt: time.Now().UTC()}
		submissionJSON, err := json.Marshal(submission)
		if err != nil {
			http.Error(w, "не удалось преобразовать submission в JSON", http.StatusInternalServerError)
			return
		}
		submissionPath := filepath.Join("submissions", fileID+".json")
		err = os.WriteFile(submissionPath, submissionJSON, 0644)
		if err != nil {
			http.Error(w, "не удалось записать submission в файл", http.StatusInternalServerError)
			return
		}

		analysisResp, err := client.Post(analysisURL+"/analyze/"+fileID, "application/json", reader)

		if err != nil {
			http.Error(w, "анализатор недоступен", http.StatusBadGateway)
			return
		}
		defer analysisResp.Body.Close()
		analysisBody, err := io.ReadAll(analysisResp.Body)
		if err != nil {
			http.Error(w, "не удалось прочитать ответ анализатора", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", analysisResp.Header.Get("Content-Type"))
		w.WriteHeader(analysisResp.StatusCode)
		w.Write(analysisBody)

	})

	err := http.ListenAndServe(":8082", nil)
	if err != nil {
		fmt.Println(err)
		return
	}
}
