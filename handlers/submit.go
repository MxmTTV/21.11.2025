package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	localstorage "reportService/local-storage"
	"time"
)

func AcceptURLHandler(w http.ResponseWriter, r *http.Request, store *localstorage.TaskStore) {
	log.Println("Получен запрос от обработчика")
	var req struct {
		URLs []string `json:"urls"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "неизвестный JSON", http.StatusBadRequest)
	}

	if len(req.URLs) == 0 {
		http.Error(w, "требуется ссылка", http.StatusBadRequest)
		return
	}

	task := &localstorage.Task{
		URL: req.URLs,
	}
	taskID := store.Add(task)
	go checkTask(taskID, store)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"task_id": taskID})
}

func checkTask(taskID int, store *localstorage.TaskStore) {
	tasks := store.Get(taskID)
	if tasks == nil {
		log.Printf("задача %d не найдена", taskID)
		return
	}

	for _, url := range tasks.URL {
		status := checkURL(url)
		store.Update(taskID, url, status)
	}
}

func checkURL(url string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "unavaliable"
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "unavaliable"
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return "available"
	}
	return "unavailable"
}
