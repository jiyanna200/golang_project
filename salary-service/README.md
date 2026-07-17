# Salary Calculator Service

Calculates salary including HRA and DA.

## Run

```bash
go run main.go
```

## Endpoint

```http
GET /salary?basic=50000
```

## Example

```bash
curl "http://localhost:8080/salary?basic=50000"
```