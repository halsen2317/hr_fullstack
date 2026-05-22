package grpcserver

import (
	"context"
	"log"
	"strings"

	"logic-grpc-service/internal/oss"
	"logic-grpc-service/internal/repository"
	"logic-grpc-service/internal/service"
	pb "logic-grpc-service/proto/application"
)

type ApplicationServer struct {
	pb.UnimplementedApplicationServiceServer
	svc           *service.ApplicationService
	candidateRepo *repository.CandidateProfileRepository
	resumeRepo    *repository.ResumeRepository
	jobRepo       *repository.JobRepository
}

func NewApplicationServer() *ApplicationServer {
	return &ApplicationServer{
		svc:           service.NewApplicationService(),
		candidateRepo: repository.NewCandidateProfileRepository(),
		resumeRepo:    repository.NewResumeRepository(),
		jobRepo:       repository.NewJobRepository(),
	}
}

func (s *ApplicationServer) Apply(ctx context.Context, req *pb.ApplyRequest) (*pb.ApplyResponse, error) {
	err := s.svc.Apply(req.JobId, req.CandidateId)
	if err != nil {
		code := int32(500)
		msg := err.Error()
		if strings.Contains(msg, "完善") || strings.Contains(msg, "上传") || strings.Contains(msg, "已投递") {
			code = 401
		}
		return &pb.ApplyResponse{Code: code, Message: msg}, nil
	}
	return &pb.ApplyResponse{Code: 0, Message: "投递成功"}, nil
}

func (s *ApplicationServer) ListByHR(ctx context.Context, req *pb.ListByHRRequest) (*pb.ListByHRResponse, error) {
	apps, total, err := s.svc.ListByHR(req.HrId, req.JobId, int(req.Page), int(req.PageSize))
	if err != nil {
		return &pb.ListByHRResponse{Code: 500, Message: err.Error()}, nil
	}
	var list []*pb.ApplicationInfo
	for _, a := range apps {
		info := &pb.ApplicationInfo{
			Id: a.ID, JobId: a.JobID, CandidateId: a.CandidateID,
			Status: a.Status, CreatedAt: a.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		job, err := s.jobRepo.FindByID(a.JobID)
		if err == nil && job != nil {
			info.JobTitle = job.Title
		}
		profile, err := s.candidateRepo.FindByUserID(a.CandidateID)
		if err == nil && profile != nil {
			info.CandidateName = profile.RealName
			info.CandidatePhone = profile.Phone
			info.Education = profile.Education
			info.University = profile.University
			info.Experience = profile.Experience
			info.Skills = profile.Skills
		}
		resume, err := s.resumeRepo.FindByUserID(a.CandidateID)
		if err == nil && resume != nil {
			info.ResumeId = resume.ID
			info.ResumeFileName = resume.FileName
			url, urlErr := oss.GenerateDownloadURL(resume.OSSKey, 600)
			if urlErr == nil {
				info.ResumeDownloadUrl = url
			} else {
				log.Printf("generate resume download url: %v", urlErr)
			}
		}
		list = append(list, info)
	}
	return &pb.ListByHRResponse{Code: 0, Message: "success", Applications: list, Total: total}, nil
}

func (s *ApplicationServer) CheckApplied(ctx context.Context, req *pb.CheckAppliedRequest) (*pb.CheckAppliedResponse, error) {
	applied, err := s.svc.CheckApplied(req.JobId, req.CandidateId)
	if err != nil {
		return &pb.CheckAppliedResponse{Code: 500, Message: err.Error()}, nil
	}
	return &pb.CheckAppliedResponse{Code: 0, Message: "success", Applied: applied}, nil
}
