# Book Management gRPC API

## Description
REST API berbasis gRPC untuk sistem manajemen buku dengan JWT authentication, MongoDB, scheduler, Docker, dan unit testing.

## Tech Stack
- Go
- gRPC
- Protocol Buffers
- MongoDB
- JWT
- Docker
- Google Cloud Run

## Run Locally

```bash
go run cmd/server/main.go
```

## Run with Docker
docker build -t "build-name" .
docker run --rm -p 50051:50051 \
  -e PORT=50051 \
  -e MONGO_URI=mongodb://host.docker.internal:27017 \
  -e DB_NAME=YOUR_DB_NAME \
  -e JWT_SECRET=YOUR-JWT-SECRET \
  "build-name"

## Run with Docker Compose
docker compose up --build

## Unit Test
go test ./...

## gRPC Methods
### AuthService
* Register
* Login

### BookService
* CreateBook
* GetBooks
* GetBookByID
* UpdateBook
* DeleteBook

### BorrowService
* BorrowBook
* ReturnBook
* GetBorrowedBooks

### Authentication
Postman Metadata :
authorization: Bearer <token>

## Swagger Documentation
docs/swagger.yaml

Deployment URL
https://p3-gc02-158772468608.asia-southeast2.run.app/