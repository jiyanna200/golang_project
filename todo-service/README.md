# ToDo CRUD Service

A simple task management REST API.

## Run

```bash
go run main.go
```

## Endpoints

### Create Task

```http
POST /tasks
```

### Get Tasks

```http
GET /tasks
```

### Get Task By ID

```http
GET /tasks/{id}
```

### Update Task

```http
PUT /tasks/{id}
```

### Delete Task

```http
DELETE /tasks/{id}
```