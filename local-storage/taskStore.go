package local_storage

import (
	"encoding/json"
	"os"
	"sync"
)

type Task struct {
	ID     int               `json:"id"`
	URL    []string          `json:"url"`
	IsDone bool              `json:"is_done"`
	Status map[string]string `json:"status"`
}

type TaskStore struct {
	mutex  sync.RWMutex
	Tasks  map[int]*Task
	NextID int
}

func NewTaskStore() *TaskStore {
	return &TaskStore{
		Tasks:  make(map[int]*Task),
		NextID: 1,
	}
}

func (store *TaskStore) Add(task *Task) int {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	task.ID = store.NextID
	task.Status = make(map[string]string)
	for _, url := range task.URL {
		task.Status[url] = "Присвоен статус"
	}

	store.Tasks[store.NextID] = task
	id := store.NextID
	store.NextID++
	return id
}

func (store *TaskStore) Get(id int) *Task {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	return store.Tasks[id]
}

func (store *TaskStore) GetTasksByID(ids []int) []*Task {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	var result []*Task
	for _, id := range ids {
		if task, ok := store.Tasks[id]; ok {
			statusCopy := make(map[string]string)
			for k, v := range task.Status {
				statusCopy[k] = v
			}
			result = append(result, &Task{
				ID:     task.ID,
				URL:    append([]string(nil), task.URL...),
				Status: statusCopy,
				IsDone: task.IsDone,
			})
		}
	}
	return result
}

func (store *TaskStore) Update(taskID int, url string, status string) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	task, ok := store.Tasks[taskID]
	if ok {
		task.Status[url] = status
	}
}

func (store *TaskStore) SaveTasksInFile(tasksStorage string) error {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	data := struct {
		Tasks  map[int]*Task `json:"tasks"`
		NextID int           `json:"next_id"`
	}{
		Tasks:  store.Tasks,
		NextID: store.NextID,
	}

	file, err := os.Create(tasksStorage)
	if err != nil {
		return err
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

func (store *TaskStore) LoadTasksFromFile(tasksStorage string) error {
	file, err := os.Open(tasksStorage)
	if err != nil {
		return err
	}
	defer file.Close()

	var data struct {
		Tasks  map[int]*Task `json:"tasks"`
		NextID int           `json:"next_id"`
	}

	if err := json.NewDecoder(file).Decode(&data); err != nil {
		return err
	}

	store.mutex.Lock()
	defer store.mutex.Unlock()

	store.Tasks = data.Tasks
	store.NextID = data.NextID

	return nil
}
