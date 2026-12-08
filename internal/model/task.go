package model

import "time"

// Task represents a task managed by the application.
type Task struct {
	ID          uint      `json:"id"`          // Unique identifier for the task.
	Title       string    `json:"title"`       // Short name describing the task.
	Description string    `json:"description"` // Additional details about the task.
	Status      string    `json:"status"`      // Current status, such as pending or completed.
	CreatedAt   time.Time `json:"created_at"`  // Time when the task was created.
}

// Task statuses supported by the application.
const (
	StatusPending   = "Pending"
	StatusCompleted = "Completed"
)
