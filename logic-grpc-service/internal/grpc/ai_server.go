package grpcserver

import (
	"context"

	"logic-grpc-service/internal/ai"
	pb "logic-grpc-service/proto/ai"
)

type AIServer struct {
	pb.UnimplementedAIServiceServer
	svc *ai.AIService
}

func NewAIServer(svc *ai.AIService) *AIServer {
	return &AIServer{svc: svc}
}

func (s *AIServer) Chat(ctx context.Context, req *pb.AIChatRequest) (*pb.AIChatResponse, error) {
	answer, err := s.svc.Chat(req.HrId, req.Question)
	if err != nil {
		return &pb.AIChatResponse{Code: 500, Message: "AI服务异常: " + err.Error()}, nil
	}
	return &pb.AIChatResponse{Code: 0, Message: "success", Answer: answer}, nil
}

func (s *AIServer) GetHistory(ctx context.Context, req *pb.GetHistoryRequest) (*pb.GetHistoryResponse, error) {
	records, err := s.svc.GetHistory(req.HrId)
	if err != nil {
		return &pb.GetHistoryResponse{Code: 500, Message: err.Error()}, nil
	}
	var list []*pb.ChatRecord
	for _, r := range records {
		list = append(list, &pb.ChatRecord{
			Id: r.ID, HrId: r.HRID, Role: r.Role,
			Content: r.Content, CreatedAt: r.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &pb.GetHistoryResponse{Code: 0, Message: "success", Records: list}, nil
}
