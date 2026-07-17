# Calculator Service

A simple REST API built with Go that performs basic arithmetic operations.

## Features

- Addition
- Subtraction
- Multiplication
- Division

## Run

```bash
go run main.go
```

## Endpoints

### Add

```http
GET /add?a=10&b=5
```

### Subtract

```http
GET /sub?a=10&b=5
```

### Multiply

```http
GET /mul?a=10&b=5
```

### Divide

```http
GET /div?a=10&b=5
```

## Example

```bash
curl "http://localhost:8080/add?a=10&b=5"
```