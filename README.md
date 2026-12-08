# Task Management REST API using Go and Gin

A beginner-friendly REST API for creating and managing tasks. The application is built with Go and Gin and uses a thread-safe in-memory repository.

## Project Overview

The API supports the core task CRUD operations: create tasks, retrieve one or all tasks, update a task, and delete a task. Each task has an ID, title, description, status, and creation timestamp.

The server listens on port `8080`. Task endpoints are grouped under `/api/v1`, and a health endpoint is available at `/health`.

## Objectives

This project demonstrates:

- A layered backend architecture that separates HTTP handling, task rules, data access, and the task model.
- REST API design using HTTP methods, versioned URLs, JSON request and response bodies, and standard HTTP status codes.
- Dependency injection through constructors and an interface-based repository boundary.
- Basic input validation and consistent error responses.

## Technologies Used

| Technology | Use |
| --- | --- |
| Go | Application language; the module declares Go `1.27.2`. |
| Gin | HTTP router, middleware, request binding, and JSON responses. |
| In-memory storage | A Go map protected by `sync.RWMutex`; data lasts only for the current process. |
| JSON | Request and response format. |
| Postman | Suggested tool for manually sending and checking API requests. |

## Features

- Create tasks with a required title and optional description and status.
- List all tasks or retrieve one task by its ID.
- Update a task's title, description, and status while preserving its ID and original creation time.
- Delete a task.
- Trim surrounding whitespace from titles and descriptions and reject titles that are empty after trimming.
- Default an omitted or empty create status to `Pending`; accept only `Pending` and `Completed` as statuses.
- Return consistent JSON error objects for invalid input, missing tasks, and unexpected server errors.
- Protect concurrent in-memory repository access with a read/write mutex.

## Architecture

The application separates responsibilities across four layers:

| Layer | Responsibility |
| --- | --- |
| Model | Defines the `Task` data structure, JSON field names, and supported status constants. |
| Handler | Binds and parses HTTP requests, calls the service, and writes HTTP responses. It contains no task storage implementation. |
| Service | Applies task input rules, sets creation timestamps, and coordinates repository operations. |
| Repository | Defines the `TaskRepository` storage interface and implements it with a synchronized in-memory map. |

A request travels through the application in this order:

```text
HTTP request → Handler → Service → Repository → In-memory map
HTTP response ← Handler ← Service ← Repository result
```

`main.go` performs dependency injection: it creates a `MemoryTaskRepository`, passes it to `NewTaskService`, then passes the service to `NewTaskHandler`. The service uses the `TaskRepository` interface, so its task operations depend on the repository contract rather than the map implementation directly.

## Project Structure

```text
.
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── handler/
│   │   └── task_handler.go
│   ├── model/
│   │   └── task.go
│   ├── repository/
│   │   ├── memory_task_repository.go
│   │   └── task_repository.go
│   └── service/
│       └── task_service.go
├── go.mod
└── go.sum
```

## Installation and Setup

### Prerequisites

- Install Go. Use a version compatible with the Go version declared in `go.mod` (`1.27.2`).
- Git, if you are cloning the project.

### Clone and prepare

Replace the placeholder URL with the repository's actual Git URL:

```bash
git clone <repository-url>
cd <repository-directory>
go mod download
```

### Run the server

From the project root:

```bash
go run ./cmd/server
```

The API will be available at `http://localhost:8080`. The server logs requests through Gin's default middleware. Stop it with `Ctrl+C`.

## API Documentation

All task endpoints use the base URL `http://localhost:8080/api/v1`. Request and response bodies use JSON. The task status values are case-sensitive: `Pending` and `Completed`.

### Create a task

**POST** `/api/v1/tasks` — creates a task. `title` is required; `description` and `status` are optional. An omitted or empty `status` defaults to `Pending`.

Request:

```json
{
  "title": "Prepare project report",
  "description": "Summarize the current project status",
  "status": "Pending"
}
```

Successful response — **201 Created**:

```json
{
  "id": 1,
  "title": "Prepare project report",
  "description": "Summarize the current project status",
  "status": "Pending",
  "created_at": "2026-12-08T12:00:00Z"
}
```

The returned ID and timestamp are assigned at runtime and will vary.

### List all tasks

**GET** `/api/v1/tasks` — returns all stored tasks. When there are no tasks, the response is an empty JSON array.

Successful response — **200 OK**:

```json
[
  {
    "id": 1,
    "title": "Prepare project report",
    "description": "Summarize the current project status",
    "status": "Pending",
    "created_at": "2026-12-08T12:00:00Z"
  }
]
```

### Get a task by ID

**GET** `/api/v1/tasks/:id` — returns the task matching the positive integer `id` in the URL.

Example URL: `http://localhost:8080/api/v1/tasks/1`

Successful response — **200 OK**:

```json
{
  "id": 1,
  "title": "Prepare project report",
  "description": "Summarize the current project status",
  "status": "Pending",
  "created_at": "2026-12-08T12:00:00Z"
}
```

### Update a task

**PUT** `/api/v1/tasks/:id` — replaces a task's title, description, and status. The request must include a non-empty `title` and a supported `status`. The existing ID and `created_at` value are preserved.

Example URL: `http://localhost:8080/api/v1/tasks/1`

Request:

```json
{
  "title": "Finalize project report",
  "description": "Include the latest implementation details",
  "status": "Completed"
}
```

Successful response — **200 OK**:

```json
{
  "id": 1,
  "title": "Finalize project report",
  "description": "Include the latest implementation details",
  "status": "Completed",
  "created_at": "2026-12-08T12:00:00Z"
}
```

### Delete a task

**DELETE** `/api/v1/tasks/:id` — deletes the task with the given positive integer ID.

Example URL: `http://localhost:8080/api/v1/tasks/1`

Successful response — **204 No Content**, with no response body.

### Health check

**GET** `/health` — checks that the server is running.

Successful response — **200 OK**:

```json
{
  "message": "Server is running"
}
```

## Validation and Error Handling

- The HTTP binding layer requires a `title` field for create and update requests. The service trims the title and rejects it if it is empty after trimming.
- The service trims surrounding whitespace from descriptions.
- Status values are case-sensitive and must match `Pending` or `Completed`. Create requests with an omitted or empty status default to `Pending`; update requests must supply a supported status.
- IDs must be positive base-10 integers that fit in a `uint`. Invalid IDs receive a `400 Bad Request` response.
- Requests for valid IDs that do not exist receive `404 Not Found`.
- Errors use this JSON shape:

```json
{
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "A descriptive error message"
  }
}
```

Validation errors use code `VALIDATION_FAILED`; missing tasks use `TASK_NOT_FOUND`. Unexpected errors return `INTERNAL_SERVER_ERROR` with a generic message so internal details are not exposed.

## HTTP Status Codes

| Code | Meaning in this API |
| --- | --- |
| `200 OK` | A task was retrieved or updated, all tasks were listed, or the health check succeeded. |
| `201 Created` | A task was created successfully. |
| `204 No Content` | A task was deleted successfully; the response has no body. |
| `400 Bad Request` | The JSON body, required title, task status, or URL ID is invalid. |
| `404 Not Found` | The requested task ID does not exist. |
| `500 Internal Server Error` | An unexpected error occurred; the response contains a safe generic message. |

## Testing with Postman

1. Start the server with `go run ./cmd/server`.
2. In Postman, create a request and set its URL to `http://localhost:8080` plus one of the endpoint paths above.
3. Select the matching HTTP method.
4. For `POST` and `PUT`, choose **Body → raw → JSON** and enter the example JSON body.
5. Send the request and inspect the HTTP status and JSON response.
6. Try the flow in sequence: create a task, list tasks, retrieve it by its returned ID, update it, then delete it. A subsequent retrieval of that ID should return `404 Not Found`.
7. To check input handling, try an empty title, an unsupported status, a non-numeric ID, or a numeric ID that has no matching task.

The project does not currently include a Postman collection.

## Screenshots

<img width="1600" height="847" alt="image" src="https://github.com/user-attachments/assets/c1ef437b-3888-4d47-ac00-55a0364bb10b" />
<img width="1600" height="845" alt="image" src="https://github.com/user-attachments/assets/1f85e014-e88a-4d56-b261-faaae6640628" />
<img width="1600" height="841" alt="image" src="https://github.com/user-attachments/assets/8976ae13-60e3-4e9f-b6c7-976240865788" />
<img width="1600" height="842" alt="image" src="https://github.com/user-attachments/assets/c041c023-9367-4e86-83d7-3a9f52285793" />
<img width="1600" height="847" alt="image" src="https://github.com/user-attachments/assets/e9a95fc9-4a35-4f22-9756-f6fb2a3b7d28" />
<img width="1600" height="852" alt="image" src="https://github.com/user-attachments/assets/2392ac8c-f9ab-4838-9e8a-a26ea473b17a" />
<img width="1600" height="849" alt="image" src="https://github.com/user-attachments/assets/bbc513ba-761d-4184-960c-9812a3e600ee" />







## Important Note: In-Memory Storage

Tasks are kept only in the server process's memory. All stored tasks are lost when the server stops or restarts. This implementation is intended as a simple demonstration and does not provide persistent storage.

## Future Improvements

Possible future enhancements include:

- Integrating a persistent database.
- Adding automated unit and integration tests.
- Supporting pagination when listing tasks.
- Adding authentication and authorization.
