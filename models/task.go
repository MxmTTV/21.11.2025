package models

type Task struct {
	ID     int               `json:"id"`
	URL    []string          `json:"url"`
	IsDone bool              `json:"is_done"`
	Status map[string]string `json:"status"`
}

type TaskRequest struct {
	URL []string `json:"url"`
}

type TaskResponse struct {
	TaskID int `json:"links_num"`
}
