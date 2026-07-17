# Goroutine Demo

A simple Go program demonstrating the use of goroutines for concurrent execution.

## Concepts Covered

- Goroutines
- Concurrency
- Time package
- Asynchronous execution

## Run

```bash
go run main.go
```

## Expected Output

```text
Main function
1
2
3
4
5
```

## Source Code

The program launches a goroutine that prints numbers while the main function continues executing.

```go
go printNumbers()
```

## Technologies

- Go
- Goroutines
- Concurrency