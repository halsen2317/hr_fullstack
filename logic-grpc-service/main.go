package main

import (
	"fmt"
	"log"
	"net"

	"logic-grpc-service/config"
	"logic-grpc-service/internal/ai"
	grpcserver "logic-grpc-service/internal/grpc"
	"logic-grpc-service/internal/oss"
	"logic-grpc-service/internal/repository"

	aipb "logic-grpc-service/proto/ai"
	apppb "logic-grpc-service/proto/application"
	authpb "logic-grpc-service/proto/auth"
	candpb "logic-grpc-service/proto/candidate"
	jobpb "logic-grpc-service/proto/job"
	resumepb "logic-grpc-service/proto/resume"

	openai "github.com/cloudwego/eino-ext/components/model/openai"
	"google.golang.org/grpc"
)

func main() {
	if err := config.Load("config/config.yaml"); err != nil {
		log.Fatalf("load config: %v", err)
	}
	if err := repository.InitDB(&config.AppConfig.Database); err != nil {
		log.Fatalf("init db: %v", err)
	}
	if err := oss.Init(&config.AppConfig.OSS); err != nil {
		log.Printf("WARN: oss init failed (resume upload disabled): %v", err)
	}

	aiSvc, err := ai.NewAIService(&config.AppConfig.AI)
	if err != nil {
		log.Printf("WARN: ai service init failed: %v", err)
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", config.AppConfig.Server.GRPCPort))
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	s := grpc.NewServer()
	authpb.RegisterAuthServiceServer(s, grpcserver.NewAuthServer())
	jobpb.RegisterJobServiceServer(s, grpcserver.NewJobServer())
	candpb.RegisterCandidateServiceServer(s, grpcserver.NewCandidateServer())

	var resumeChatModel *openai.ChatModel
	if aiSvc != nil {
		resumeChatModel = aiSvc.GetChatModel()
		aipb.RegisterAIServiceServer(s, grpcserver.NewAIServer(aiSvc))
	}
	resumepb.RegisterResumeServiceServer(s, grpcserver.NewResumeServer(resumeChatModel))
	apppb.RegisterApplicationServiceServer(s, grpcserver.NewApplicationServer())

	log.Printf("logic-grpc-service starting on port %d", config.AppConfig.Server.GRPCPort)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
