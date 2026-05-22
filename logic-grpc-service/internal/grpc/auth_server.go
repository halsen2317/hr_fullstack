package grpcserver

import (
	"context"
	"strings"

	"logic-grpc-service/internal/service"
	pb "logic-grpc-service/proto/auth"
)

type AuthServer struct {
	pb.UnimplementedAuthServiceServer
	svc *service.AuthService
}

func NewAuthServer() *AuthServer {
	return &AuthServer{svc: service.NewAuthService()}
}

func (s *AuthServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	userID, err := s.svc.Register(req.Username, req.Password, req.Role)
	if err != nil {
		msg := err.Error()
		code := int32(5000)
		if strings.Contains(msg, "required") || strings.Contains(msg, "invalid role") {
			code = 4001
		}
		if strings.Contains(msg, "already exists") {
			code = 4001
		}
		return &pb.RegisterResponse{Code: code, Message: msg}, nil
	}
	return &pb.RegisterResponse{Code: 0, Message: "success", UserId: userID}, nil
}

func (s *AuthServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	token, userID, role, err := s.svc.Login(req.Username, req.Password)
	if err != nil {
		msg := err.Error()
		code := int32(5000)
		if strings.Contains(msg, "required") || strings.Contains(msg, "invalid") {
			code = 4001
		}
		return &pb.LoginResponse{Code: code, Message: msg}, nil
	}
	return &pb.LoginResponse{
		Code: 0, Message: "success",
		Token: token, UserId: userID, Role: role,
	}, nil
}
