package repository

import (
	"errors"

	"task-management-api/internal/model"
)

// ErrTaskNotFound is returned when a requested task does not exist.
var ErrTaskNotFound = errors.New("task not found")

// TaskRepository describes the storage operations available for tasks.
type TaskRepository interface {
	// Create stores a new task and returns it with its assigned ID.
	Create(task model.Task) (model.Task, error)

	// GetAll returns every task currently stored.
	GetAll() []model.Task

	// GetByID returns the task with the given ID, or ErrTaskNotFound.
	GetByID(id uint) (model.Task, error)

	// Update replaces the editable fields of an existing task.
	// The repository preserves the task's original ID and creation time.
	Update(id uint, updatedTask model.Task) (model.Task, error)

	// Delete removes the task with the given ID, or returns ErrTaskNotFound.
	Delete(id uint) error
}
