package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"task-management-api/internal/model"
	"task-management-api/internal/repository"
	"task-management-api/internal/service"
)

// TaskServiceDependency lists the service operations required by the HTTP handlers.
type TaskServiceDependency interface {
	CreateTask(title, description, status string) (model.Task, error)
	GetAllTasks() []model.Task
	GetTaskByID(id uint) (model.Task, error)
	UpdateTask(id uint, title, description, status string) (model.Task, error)
	DeleteTask(id uint) error
}

// TaskHandler translates HTTP requests into calls to the task service.
type TaskHandler struct {
	taskService TaskServiceDependency
}

// NewTaskHandler creates a handler that uses the supplied task service.
func NewTaskHandler(taskService TaskServiceDependency) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

// CreateTaskRequest contains the fields accepted when creating a task.
type CreateTaskRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

// UpdateTaskRequest contains the fields accepted when updating a task.
type UpdateTaskRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}

// CreateTask binds a JSON request, delegates task creation, and returns the created task.
func (handler *TaskHandler) CreateTask(c *gin.Context) {
	var request CreateTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "VALIDATION_FAILED", "Invalid request body: "+err.Error())
		return
	}

	task, err := handler.taskService.CreateTask(request.Title, request.Description, request.Status)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, task)
}

// GetAllTasks returns all tasks, using an empty JSON array when none exist.
func (handler *TaskHandler) GetAllTasks(c *gin.Context) {
	tasks := handler.taskService.GetAllTasks()
	if tasks == nil {
		tasks = []model.Task{}
	}

	c.JSON(http.StatusOK, tasks)
}

// GetTaskByID parses the URL ID, retrieves its task, and returns it as JSON.
func (handler *TaskHandler) GetTaskByID(c *gin.Context) {
	id, err := parseTaskID(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	task, err := handler.taskService.GetTaskByID(id)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, task)
}

// UpdateTask validates the URL ID and JSON body before delegating the update.
func (handler *TaskHandler) UpdateTask(c *gin.Context) {
	id, err := parseTaskID(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	var request UpdateTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "VALIDATION_FAILED", "Invalid request body: "+err.Error())
		return
	}

	task, err := handler.taskService.UpdateTask(id, request.Title, request.Description, request.Status)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, task)
}

// DeleteTask validates the URL ID and removes its task without a response body.
func (handler *TaskHandler) DeleteTask(c *gin.Context) {
	id, err := parseTaskID(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
		return
	}

	if err := handler.taskService.DeleteTask(id); err != nil {
		writeServiceError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// parseTaskID accepts only positive base-10 IDs that fit in a uint.
func parseTaskID(value string) (uint, error) {
	id, err := strconv.ParseUint(value, 10, strconv.IntSize)
	if err != nil || id == 0 {
		return 0, errors.New("ID must be a positive integer")
	}

	return uint(id), nil
}

// writeServiceError maps known service errors to client responses and hides unexpected details.
func writeServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		writeError(c, http.StatusBadRequest, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, repository.ErrTaskNotFound):
		writeError(c, http.StatusNotFound, "TASK_NOT_FOUND", "Task not found")
	default:
		writeError(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "An unexpected error occurred")
	}
}

// writeError sends error responses in the API's consistent JSON format.
func writeError(c *gin.Context, statusCode int, code, message string) {
	c.JSON(statusCode, errorResponse{
		Error: errorDetail{
			Code:    code,
			Message: message,
		},
	})
}
