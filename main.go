// main.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"reportService/handlers"
	"reportService/local-storage"
)

const (
	task = "tasks.json"
)

func main() {
	store := local_storage.NewTaskStore()

	if err := store.LoadTasksFromFile(task); err != nil {
		if !os.IsNotExist(err) {
			log.Printf("Не удалось загрузить задачи из %s: %v", task, err)
		} else {
			log.Println("Файл задач не найден — создаём новый")
		}
	} else {
		log.Println("Задачи успешно загружены из файла")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
		handlers.AcceptURLHandler(w, r, store)
	})
	mux.HandleFunc("/report", func(w http.ResponseWriter, r *http.Request) {
		handlers.GiveHandler(w, r, store)
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		log.Println("Сервер запущен на http://localhost:8080")
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatalf("Сервер упал: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Получен сигнал остановки, завершаем выполнение")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	time.Sleep(200 * time.Millisecond)

	if err := store.SaveTasksInFile(task); err != nil {
		log.Printf("Ошибка сохранения задач: %v", err)
	} else {
		log.Println("Задачи сохранены в файл")
	}

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("⚠Сервер не остановился корректно: %v", err)
	} else {
		log.Println("Сервер остановлен")
	}
}
