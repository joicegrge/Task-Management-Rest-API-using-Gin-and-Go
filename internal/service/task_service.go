package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"task-management-api/internal/model"
	"task-management-api/internal/repository"
)

// ErrInvalidInput indicates that a service method received invalid task data or an invalid ID.
var ErrInvalidInput = errors.New("invalid input")

// TaskService applies task rules before passing operations to a repository.
type TaskService struct {
	taskRepository repository.TaskRepository
}

// NewTaskService creates a TaskService with the supplied repository implementation.
func NewTaskService(taskRepository repository.TaskRepository) TaskService {
	return TaskService{taskRepository: taskRepository}
}

// CreateTask trims and validates task fields, sets its creation time, and stores it.
func (service TaskService) CreateTask(title, description, status string) (model.Task, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	if title == "" {
		return model.Task{}, fmt.Errorf("%w: title cannot be empty", ErrInvalidInput)
	}

	if status == "" {
		status = model.StatusPending
	}
	if err := validateStatus(status); err != nil {
		return model.Task{}, err
	}

	task := model.Task{
		Title:       title,
		Description: description,
		Status:      status,
		CreatedAt:   time.Now().UTC(),
	}

	createdTask, err := service.taskRepository.Create(task)
	if err != nil {
		return model.Task{}, fmt.Errorf("create task in repository: %w", err)
	}

	return createdTask, nil
}

// GetAllTasks retrieves all tasks through the repository interface.
func (service TaskService) GetAllTasks() []model.Task {
	return service.taskRepository.GetAll()
}

// GetTaskByID retrieves a task by ID, rejecting zero as an invalid identifier.
func (service TaskService) GetTaskByID(id uint) (model.Task, error) {
	if id == 0 {
		return model.Task{}, fmt.Errorf("%w: task ID must be greater than zero", ErrInvalidInput)
	}

	task, err := service.taskRepository.GetByID(id)
	if err != nil {
		return model.Task{}, fmt.Errorf("get task from repository: %w", err)
	}

	return task, nil
}

// UpdateTask validates the new fields and saves them while preserving task identity and creation time.
func (service TaskService) UpdateTask(id uint, title, description, status string) (model.Task, error) {
	if id == 0 {
		return model.Task{}, fmt.Errorf("%w: task ID must be greater than zero", ErrInvalidInput)
	}

	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	if title == "" {
		return model.Task{}, fmt.Errorf("%w: title cannot be empty", ErrInvalidInput)
	}
	if err := validateStatus(status); err != nil {
		return model.Task{}, err
	}

	existingTask, err := service.taskRepository.GetByID(id)
	if err != nil {
		return model.Task{}, fmt.Errorf("get task before update: %w", err)
	}

	updatedTask := model.Task{
		ID:          existingTask.ID,
		Title:       title,
		Description: description,
		Status:      status,
		CreatedAt:   existingTask.CreatedAt,
	}

	savedTask, err := service.taskRepository.Update(id, updatedTask)
	if err != nil {
		return model.Task{}, fmt.Errorf("update task in repository: %w", err)
	}

	return savedTask, nil
}

// DeleteTask removes a task, rejecting zero as an invalid identifier.
func (service TaskService) DeleteTask(id uint) error {
	if id == 0 {
		return fmt.Errorf("%w: task ID must be greater than zero", ErrInvalidInput)
	}

	if err := service.taskRepository.Delete(id); err != nil {
		return fmt.Errorf("delete task from repository: %w", err)
	}

	return nil
}

// validateStatus checks that a status matches one of the supported model constants.
func validateStatus(status string) error {
	if status != model.StatusPending && status != model.StatusCompleted {
		return fmt.Errorf("%w: status must be %q or %q", ErrInvalidInput, model.StatusPending, model.StatusCompleted)
	}

	return nil
}
