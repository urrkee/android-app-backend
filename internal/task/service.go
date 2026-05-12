package task

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateTask(task *Task) (int64, error) {
	err := task.Text == "" || task.Title == ""
	if err {
		return 0, ErrInvalidInput
	}
	return s.repo.CreateTask(task)
}

func (s *Service) GetTasks(userID int) (*[]Task, error) {
	err := userID == 0
	if err {
		return nil, ErrInvalidInput
	}
	return s.repo.GetTasks(userID)
}

func (s *Service) GetTask(id int, userID int) (*GetTaskResponseDTO, error) {
	if userID <= 0 || id <= 0 {
		return nil, ErrInvalidInput
	}

	task, err := s.repo.GetTask(id, userID)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *Service) DeleteTask(taskID int, userID int) (int64, error) {
	if userID <= 0 || taskID <= 0 {
		return 0, ErrInvalidInput
	}

	id, err := s.repo.DeleteTask(taskID, userID)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (s *Service) UpdateTask(taskID int, task *UpdateTaskRequestDTO, userID int) (int, error) {
	if userID <= 0 || taskID <= 0 || task == nil || task.Text == "" || task.Title == "" {
		return 0, ErrInvalidInput
	}

	id, err := s.repo.UpdateTask(taskID, task, userID)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (s *Service) UpdateTaskCompleted(taskID int, userID int, status *UpdateTaskStatusDTO) (int, error) {
	if userID <= 0 || taskID <= 0 || status == nil {
		return 0, ErrInvalidInput
	}

	id, err := s.repo.UpdateTaskCompleted(taskID, userID, status)
	if err != nil {
		return 0, err
	}
	return id, nil
}
