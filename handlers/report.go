package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	localstorage "reportService/local-storage"
	pdf "reportService/pdf-generator"
)

func GiveHandler(w http.ResponseWriter, r *http.Request, store *localstorage.TaskStore) {
	var req struct {
		TaskIDs []int `json:"links_num"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}

	if len(req.TaskIDs) == 0 {
		http.Error(w, "Нужно указать хотя бы один номер задачи", http.StatusBadRequest)
		return
	}

	tasks := store.GetTasksByID(req.TaskIDs)
	if len(tasks) == 0 {
		http.Error(w, "Ни одна из указанных задач не найдена", http.StatusNotFound)
		return
	}

	pdf, err := pdf.GenerateReport(tasks)
	if err != nil {
		log.Printf("Ошибка генерации PDF: %v", err)
		http.Error(w, "Ошибка при создании отчёта", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")
	w.Write(pdf)

}
