package main

import (
	"fmt"
	"log"
	"net"

	"logic-grpc-service/config"
	grpcserver "logic-grpc-service/internal/grpc"
	"logic-grpc-service/internal/repository"
	pb "logic-grpc-service/proto/auth"

	"google.golang.org/grpc"
)

func main() {
	if err := config.Load("config/config.yaml"); err != nil {
		log.Fatalf("load config: %v", err)
	}

	if err := repository.InitDB(&config.AppConfig.Database); err != nil {
		log.Fatalf("init db: %v", err)
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", config.AppConfig.Server.GRPCPort))
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterAuthServiceServer(s, grpcserver.NewAuthServer())
	// TODO: register more gRPC services in later stages

	log.Printf("logic-grpc-service starting on port %d", config.AppConfig.Server.GRPCPort)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
