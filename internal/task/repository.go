package task

import (
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) GetTask(id int, userID int) (*GetTaskResponseDTO, error) {
	var task GetTaskResponseDTO
	query := `
		SELECT id, title, text FROM tasks WHERE id = $1 AND user_id = $2
	`
	err := r.db.QueryRow(query, id, userID).Scan(&task.ID, &task.Title, &task.Text)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	return &task, nil
}

func (r *Repository) GetTasks(userID int) (*[]Task, error) {

	query := `
		SELECT id, user_id, title, text
        FROM tasks
        WHERE user_id = $1
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	tasks := []Task{}

	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.UserID, &task.Title, &task.Text)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &tasks, nil

}

func (r *Repository) CreateTask(task *Task) (int64, error) {
	query := `
		INSERT INTO tasks (user_id, title, text)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	var taskID int64
	err := r.db.QueryRow(query, task.UserID, task.Title, task.Text).Scan(&taskID)
	if err != nil {
		return 0, err
	}
	return taskID, nil
}

func (r *Repository) DeleteTask(taskID int, userID int) (int64, error) {
	query := `
		DELETE FROM tasks WHERE id = $1 AND user_id = $2 RETURNING id
	`
	var deletedID int64
	err := r.db.QueryRow(query, taskID, userID).Scan(&deletedID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, ErrTaskNotFound
		}
		return 0, err
	}

	return deletedID, nil
}

func (r *Repository) UpdateTask(taskID int, task *UpdateTaskRequestDTO, userID int) (int, error) {
	query := `
		UPDATE tasks
		SET title = $1, text = $2
		WHERE id = $3 AND user_id = $4
		RETURNING id
	`
	var updatedID int
	err := r.db.QueryRow(query, task.Title, task.Text, taskID, userID).Scan(&updatedID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, ErrTaskNotFound
		}
		return 0, err
	}

	return updatedID, nil
}

func (r *Repository) UpdateTaskCompleted(taskID int, userID int, status *UpdateTaskStatusDTO) (int, error) {
	query := `
		UPDATE tasks SET completed = $1 WHERE id =$2 AND user_id = $3 RETURNING id
	`
	var updatedID int
	err := r.db.QueryRow(query, status.Completed, taskID, userID).Scan(&updatedID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, ErrTaskNotFound
		}
		return 0, err
	}
	return updatedID, nil
}
