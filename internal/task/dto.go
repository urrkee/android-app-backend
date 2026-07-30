package task

type GetTaskResponseDTO struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Text      string `json:"text"`
	Completed bool   `json:"completed"`
}

type GetTasksResponseDTO struct {
	ID         int    `json:"id"`
	Tasks      []Task `json:"tasks"`
	TotalCount int    `json:"total_count"`
}

type CreateTaskDTO struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

type UpdateTaskRequestDTO struct {
	Title     string `json:"title"`
	Text      string `json:"text"`
	Completed bool   `json:"completed"`
}

type UpdateTaskStatusDTO struct {
	Completed bool `json:"completed"`
}
