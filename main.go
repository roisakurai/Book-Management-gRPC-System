package main

import (
	"log"
	"net"
	"os"
	"p3-gc02/internal/config"
	handler "p3-gc02/internal/handlers"
	"p3-gc02/internal/middleware"
	repository "p3-gc02/internal/repositories"
	"p3-gc02/internal/scheduler"
	service "p3-gc02/internal/services"
	"p3-gc02/proto/bookpb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	config.ConnectDB()
	scheduler.StartOverdueScheduler(config.DB)

	port := os.Getenv("PORT")
	if port == "" {
		port = "50051"
	}

	userRepo := repository.NewUserRepository(config.DB)
	authService := service.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService)

	bookRepo := repository.NewBookRepository(config.DB)
	bookService := service.NewBookService(bookRepo)
	bookHandler := handler.NewBookHandler(bookService)

	borrowRepo := repository.NewBorrowRepository(config.DB)
	borrowService := service.NewBorrowService(bookRepo, borrowRepo)
	borrowHandler := handler.NewBorrowHandler(borrowService)

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal("Failed to listen:", err)
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(middleware.AuthInterceptor),
	)

	bookpb.RegisterAuthServiceServer(grpcServer, authHandler)
	bookpb.RegisterBookServiceServer(grpcServer, bookHandler)
	bookpb.RegisterBorrowServiceServer(grpcServer, borrowHandler)

	reflection.Register(grpcServer)

	log.Println("gRPC server running on port", port)

	err = grpcServer.Serve(listener)
	if err != nil {
		log.Fatal("Failed to serve gRPC server:", err)
	}
}
