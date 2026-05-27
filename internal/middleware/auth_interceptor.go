package middleware

import (
	"context"
	"p3-gc02/internal/helper"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var PublicMethods = map[string]bool{
	"/book.AuthService/Register": true,
	"/book.AuthService/Login":    true,
}

func AuthInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {

	// endpoint public
	if PublicMethods[info.FullMethod] {
		return handler(ctx, req)
	}

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "metadata not provided")
	}

	authHeaders := md.Get("authorization")
	if len(authHeaders) == 0 {
		return nil, status.Error(codes.Unauthenticated, "authorization token required")
	}

	token := authHeaders[0]

	token = strings.TrimPrefix(token, "Bearer ")

	claims, err := helper.ValidateJWT(token)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}

	// simpan user_id ke context
	newCtx := context.WithValue(ctx, "user_id", claims.UserID)

	return handler(newCtx, req)
}
