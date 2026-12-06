package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func checkFile(body []byte) bool {
	return len(body) > 0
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

func fetchFile(id string, storeURL string) ([]byte, error) {
	resp, err := http.Get(storeURL + "/files/" + id)
	if err != nil {
		return []byte{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return []byte{}, fmt.Errorf("ошибка: %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return []byte{}, err
	}
	return body, nil
}

type BuildReport struct {
	FileID        string `json:"file_id"`
	Passed        bool   `json:"passed"`
	Assignment_id string `json:"assignment_id"`
	Status        string `json:"status"`
	Details       string `json:"details"`
}

type ParseAssigmentID struct {
	Assignment_id string `json:"assignment_id"`
}

func readReport(path string) (BuildReport, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return BuildReport{}, err
	}
	var report BuildReport
	err = json.Unmarshal(bytes, &report)
	if err != nil {
		return BuildReport{}, err
	}
	return report, nil
}

func findReportsByAssignment(assignmentID string) ([]BuildReport, error) {
	entries, err := os.ReadDir("reports")
	if err != nil {
		return []BuildReport{}, err
	}
	result := make([]BuildReport, 0, 0)
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			path := filepath.Join("reports", entry.Name())
			report, err := readReport(path)
			if err != nil {
				return []BuildReport{}, err
			}
			if report.Assignment_id == assignmentID {
				result = append(result, report)
			}
		}
	}
	return result, nil
}

func main() {
	storeURL := os.Getenv("STORE_URL")
	if storeURL == "" {
		storeURL = "http://localhost:8080"
	}

	http.HandleFunc("POST /analyze/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !checkID(id) {
			http.Error(w, "некорректное имя файла", http.StatusBadRequest)
			return
		}
		body, err := fetchFile(id, storeURL)
		if err != nil {
			http.Error(w, "не удалось прочитать файл", http.StatusInternalServerError)
			return
		}

		var parserID ParseAssigmentID
		err = json.NewDecoder(r.Body).Decode(&parserID)
		if err != nil || len(parserID.Assignment_id) == 0 {
			http.Error(w, "не удалось прочитать тело запроса", http.StatusBadRequest)
			return
		}

		report := BuildReport{FileID: id, Passed: checkFile(body)}
		report.Assignment_id = parserID.Assignment_id
		report.Status = "completed"
		if report.Passed {
			report.Details = fmt.Sprintf("файл содержит %d байт", len(body))
		} else {
			report.Details = "файл пустой"
		}
		bytes, err := json.Marshal(report)
		if err != nil {
			http.Error(w, "не удалось выполнить преобразования к json", http.StatusInternalServerError)
			return
		}

		reportPath := filepath.Join("reports", id+".json")
		err = os.WriteFile(reportPath, bytes, 0644)
		if err != nil {
			http.Error(w, "не удалось выполнить запись в файл", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(bytes)
	})
	http.HandleFunc("GET /reports/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !checkID(id) {
			http.Error(w, "некорректное имя файла", http.StatusBadRequest)
			return
		}
		reportPath := filepath.Join("reports", id+".json")
		bytes, err := os.ReadFile(reportPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				http.Error(w, "файл не найден", http.StatusNotFound)
				return
			}
			http.Error(w, "не удалось выполнить чтение файла", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(bytes)

	})

	http.HandleFunc("GET /assignments/{id}/reports", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		reports, err := findReportsByAssignment(id)
		if err != nil {
			http.Error(w, "не удалось составить список", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(w).Encode(reports)
		if err != nil {
			http.Error(w, "не удалось выполнить запись в JSON", http.StatusInternalServerError)
			return
		}
	})

	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		fmt.Println(err)
		return
	}

}
