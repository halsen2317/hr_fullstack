package grpcclient

import (
	"fmt"
	"log"

	"web-gin-service/config"
	aipb "web-gin-service/proto/ai"
	apppb "web-gin-service/proto/application"
	authpb "web-gin-service/proto/auth"
	candpb "web-gin-service/proto/candidate"
	jobpb "web-gin-service/proto/job"
	resumepb "web-gin-service/proto/resume"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	AuthClient        authpb.AuthServiceClient
	JobClient         jobpb.JobServiceClient
	CandidateClient   candpb.CandidateServiceClient
	ResumeClient      resumepb.ResumeServiceClient
	ApplicationClient apppb.ApplicationServiceClient
	AIClient          aipb.AIServiceClient
	conn              *grpc.ClientConn
)

func Init() error {
	target := config.AppConfig.GRPC.Target()
	var err error
	conn, err = grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("dial logic service: %w", err)
	}

	AuthClient = authpb.NewAuthServiceClient(conn)
	JobClient = jobpb.NewJobServiceClient(conn)
	CandidateClient = candpb.NewCandidateServiceClient(conn)
	ResumeClient = resumepb.NewResumeServiceClient(conn)
	ApplicationClient = apppb.NewApplicationServiceClient(conn)
	AIClient = aipb.NewAIServiceClient(conn)

	log.Printf("gRPC client connected to %s", target)
	return nil
}

func Close() {
	if conn != nil {
		conn.Close()
	}
}
