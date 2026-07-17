# Temperature Converter Service

Converts Celsius to Fahrenheit.

## Run

```bash
go run main.go
```

## Endpoint

```http
GET /convert?celsius=25
```

## Example

```bash
curl "http://localhost:8080/convert?celsius=25"
```