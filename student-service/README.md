# Student Service

REST API for managing student records.

## Run

```bash
go run student_service.go
```

## Endpoints

### Create Student

```http
POST /students
```

### Get Students

```http
GET /students
```

## Example

```bash
curl -X POST http://localhost:8080/students \
-H "Content-Type: application/json" \
-d '{"id":1,"name":"John"}'
```