# Login Service

Simple authentication API built with Go.

## Run

```bash
go run main.go
```

## Endpoint

### Login

```http
POST /login
```

## Example

```bash
curl -X POST http://localhost:8080/login \
-H "Content-Type: application/json" \
-d '{"username":"admin","password":"admin"}'
```