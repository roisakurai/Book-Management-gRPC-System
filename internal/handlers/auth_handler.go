package handler

import (
	"context"
	service "p3-gc02/internal/services"
	"p3-gc02/proto/bookpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthHandler struct {
	bookpb.UnimplementedAuthServiceServer
	AuthService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		AuthService: authService,
	}
}

func (h *AuthHandler) Register(ctx context.Context, req *bookpb.RegisterRequest) (*bookpb.AuthResponse, error) {
	token, err := h.AuthService.Register(req.Username, req.Password)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &bookpb.AuthResponse{
		Token:   token,
		Message: "register success",
	}, nil
}

func (h *AuthHandler) Login(ctx context.Context, req *bookpb.LoginRequest) (*bookpb.AuthResponse, error) {
	token, err := h.AuthService.Login(req.Username, req.Password)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	return &bookpb.AuthResponse{
		Token:   token,
		Message: "login success",
	}, nil
}
