package repository

import (
	"sync"

	"task-management-api/internal/model"
)

// MemoryTaskRepository stores tasks in memory and protects them from concurrent access.
type MemoryTaskRepository struct {
	mu     sync.RWMutex
	tasks  map[uint]model.Task
	nextID uint
}

// Create assigns the next available ID and stores the task.
func (repository *MemoryTaskRepository) Create(task model.Task) (model.Task, error) {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	// Initialize the map here so the zero value of the repository is usable.
	if repository.tasks == nil {
		repository.tasks = make(map[uint]model.Task)
	}

	// IDs start at one and increase for each created task.
	if repository.nextID == 0 {
		repository.nextID = 1
	}
	task.ID = repository.nextID
	repository.nextID++
	repository.tasks[task.ID] = task

	return task, nil
}

// GetAll returns a slice containing every stored task.
func (repository *MemoryTaskRepository) GetAll() []model.Task {
	repository.mu.RLock()
	defer repository.mu.RUnlock()

	tasks := make([]model.Task, 0, len(repository.tasks))
	for _, task := range repository.tasks {
		tasks = append(tasks, task)
	}

	return tasks
}

// GetByID looks up one task and returns ErrTaskNotFound when it is absent.
func (repository *MemoryTaskRepository) GetByID(id uint) (model.Task, error) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()

	task, exists := repository.tasks[id]
	if !exists {
		return model.Task{}, ErrTaskNotFound
	}

	return task, nil
}

// Update replaces a task while retaining its original ID and CreatedAt value.
func (repository *MemoryTaskRepository) Update(id uint, updatedTask model.Task) (model.Task, error) {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	existingTask, exists := repository.tasks[id]
	if !exists {
		return model.Task{}, ErrTaskNotFound
	}

	updatedTask.ID = existingTask.ID
	updatedTask.CreatedAt = existingTask.CreatedAt
	repository.tasks[id] = updatedTask

	return updatedTask, nil
}

// Delete removes a task and returns ErrTaskNotFound when it is absent.
func (repository *MemoryTaskRepository) Delete(id uint) error {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	if _, exists := repository.tasks[id]; !exists {
		return ErrTaskNotFound
	}

	delete(repository.tasks, id)
	return nil
}
