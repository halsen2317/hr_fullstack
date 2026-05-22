package grpcserver

import (
	"context"
	"strings"

	"logic-grpc-service/internal/service"
	pb "logic-grpc-service/proto/resume"

	openai "github.com/cloudwego/eino-ext/components/model/openai"
	"gorm.io/gorm"
)

type ResumeServer struct {
	pb.UnimplementedResumeServiceServer
	svc *service.ResumeService
}

func NewResumeServer(chatModel *openai.ChatModel) *ResumeServer {
	svc := service.NewResumeService()
	if chatModel != nil {
		svc.SetChatModel(chatModel)
	}
	return &ResumeServer{svc: svc}
}

func (s *ResumeServer) GetUploadURL(ctx context.Context, req *pb.GetUploadURLRequest) (*pb.GetUploadURLResponse, error) {
	url, ossKey, err := s.svc.GetUploadURL(req.UserId, req.FileName, req.FileSize)
	if err != nil {
		code := int32(500)
		if strings.Contains(err.Error(), "仅支持") {
			code = 401
		}
		return &pb.GetUploadURLResponse{Code: code, Message: err.Error()}, nil
	}
	return &pb.GetUploadURLResponse{Code: 0, Message: "success", UploadUrl: url, OssKey: ossKey}, nil
}

func (s *ResumeServer) SaveResumeRecord(ctx context.Context, req *pb.SaveResumeRecordRequest) (*pb.SaveResumeRecordResponse, error) {
	id, err := s.svc.SaveRecord(req.UserId, req.OssKey, req.FileName, req.FileSize)
	if err != nil {
		code := int32(500)
		if strings.Contains(err.Error(), "校验失败") || strings.Contains(err.Error(), "不支持") {
			code = 401
		}
		return &pb.SaveResumeRecordResponse{Code: code, Message: err.Error()}, nil
	}
	return &pb.SaveResumeRecordResponse{Code: 0, Message: "success", ResumeId: id}, nil
}

func (s *ResumeServer) GetDownloadURL(ctx context.Context, req *pb.GetDownloadURLRequest) (*pb.GetDownloadURLResponse, error) {
	url, err := s.svc.GetDownloadURL(req.ResumeId, req.UserId)
	if err != nil {
		code := int32(500)
		if strings.Contains(err.Error(), "无权") {
			code = 403
		}
		return &pb.GetDownloadURLResponse{Code: code, Message: err.Error()}, nil
	}
	return &pb.GetDownloadURLResponse{Code: 0, Message: "success", DownloadUrl: url}, nil
}

func (s *ResumeServer) GetResumeInfo(ctx context.Context, req *pb.GetResumeInfoRequest) (*pb.GetResumeInfoResponse, error) {
	resume, err := s.svc.GetInfo(req.UserId)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return &pb.GetResumeInfoResponse{Code: 0, Message: "success"}, nil
		}
		return &pb.GetResumeInfoResponse{Code: 500, Message: err.Error()}, nil
	}
	return &pb.GetResumeInfoResponse{
		Code: 0, Message: "success",
		Resume: &pb.ResumeInfo{
			Id: resume.ID, UserId: resume.UserID,
			OssKey: resume.OSSKey, FileName: resume.FileName,
			FileSize: resume.FileSize, CreatedAt: resume.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	}, nil
}

func (s *ResumeServer) ParseResume(ctx context.Context, req *pb.ParseResumeRequest) (*pb.ParseResumeResponse, error) {
	fields, err := s.svc.ParseResume(req.OssKey)
	if err != nil {
		return &pb.ParseResumeResponse{Code: 500, Message: err.Error()}, nil
	}
	return &pb.ParseResumeResponse{
		Code: 0, Message: "success",
		RealName: fields.RealName, Phone: fields.Phone,
		Education: fields.Education, University: fields.University,
		Experience: fields.Experience, ProjectExperience: fields.ProjectExperience,
		Skills: fields.Skills,
	}, nil
}
