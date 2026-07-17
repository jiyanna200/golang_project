# Go Microservices Portfolio

A collection of Go applications and microservices demonstrating:

- REST API development
- CRUD operations
- JSON handling
- Concurrency with Goroutines
- Docker containerization
- Docker Compose orchestration
- Go modules and project organization

---

## Project Structure

```text
GOLANG/
│
├── bmi-service/
├── calc-service/
├── calculator-app/
├── employee-service/
├── evenodd-service/
├── goroutine-demo/
├── hello-go/
├── login-service/
├── notes-services/
├── salary-service/
├── student-service/
├── temp-converter/
├── todo-service/
│
├── docker-compose.yml
├── go.mod
└── README.md
```

---

## Services

| Service | Description |
|----------|-------------|
| Hello Go | Basic Go application |
| Goroutine Demo | Demonstrates concurrency using goroutines |
| Calculator Service | Arithmetic operations API |
| Student Service | Student CRUD API |
| Login Service | Authentication API |
| Temperature Converter | Celsius to Fahrenheit conversion |
| Even Odd Service | Checks if a number is even or odd |
| BMI Calculator | Calculates Body Mass Index |
| Salary Calculator | Calculates salary with HRA and DA |
| ToDo Service | Task management CRUD API |
| Employee Service | Employee CRUD API |
| Notes Service | Notes CRUD API |
| Calculator App | Dockerized Python calculator application |

---

## Technologies Used

- Go
- Python
- Docker
- Docker Compose
- REST APIs
- JSON
- Git
- GitHub

---

## Running Individual Services

Navigate to the desired service folder and run:

```bash
go run main.go
```

Example:

```bash
cd calc-service
go run main.go
```

---

## Running with Docker

Build a service:

```bash
docker build -t calc-service .
```

Run a container:

```bash
docker run -p 8080:8080 calc-service
```

---

## Running All Services

Using Docker Compose:

```bash
docker compose up --build
```

Stop all services:

```bash
docker compose down
```

---

## Sample API Endpoints

### Calculator Service

```http
GET /add?a=10&b=5
GET /sub?a=10&b=5
GET /mul?a=10&b=5
GET /div?a=10&b=5
```

### Student Service

```http
POST /students
GET /students
```

### Employee Service

```http
POST /employees
GET /employees
PUT /employees/{id}
DELETE /employees/{id}
```

### Notes Service

```http
POST /notes
GET /notes
PUT /notes/{id}
DELETE /notes/{id}
```

---

## Learning Outcomes

This project demonstrates:

- Building REST APIs in Go
- Creating CRUD services
- Working with JSON requests and responses
- Using Go modules
- Understanding concurrency through goroutines
- Containerizing applications using Docker
- Managing multi-service applications with Docker Compose
- Organizing a multi-project repository

---

## Future Enhancements

- PostgreSQL Integration
- JWT Authentication
- Swagger/OpenAPI Documentation
- Unit Testing
- GitHub Actions CI/CD
- Kubernetes Deployment
- API Gateway

---

## Author

**Jiyanna Maria**

GitHub Portfolio Project – Go Microservices Collection