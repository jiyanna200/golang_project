FROM golang:1.26

WORKDIR /app

COPY . .

RUN go build -o notes-api notes-services.go

EXPOSE 8080

CMD ["./notes-api"]