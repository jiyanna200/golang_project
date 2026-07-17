# Notes CRUD Service

REST API for creating and managing notes.

## Run

```bash
go run notes-services.go
```

## Endpoints

### Create Note

```http
POST /notes
```

### Get Notes

```http
GET /notes
```

### Get Note By ID

```http
GET /notes/{id}
```

### Update Note

```http
PUT /notes/{id}
```

### Delete Note

```http
DELETE /notes/{id}
```