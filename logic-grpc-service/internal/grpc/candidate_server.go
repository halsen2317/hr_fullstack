package grpcserver

import (
	"context"
	"strings"

	"logic-grpc-service/internal/model"
	"logic-grpc-service/internal/service"
	pb "logic-grpc-service/proto/candidate"
)

type CandidateServer struct {
	pb.UnimplementedCandidateServiceServer
	svc *service.CandidateService
}

func NewCandidateServer() *CandidateServer {
	return &CandidateServer{svc: service.NewCandidateService()}
}

func profileToProto(p *model.CandidateProfile) *pb.ProfileInfo {
	if p == nil {
		return nil
	}
	return &pb.ProfileInfo{
		Id: p.ID, UserId: p.UserID,
		RealName: p.RealName, Phone: p.Phone,
		Education: p.Education, University: p.University,
		Experience: p.Experience, ProjectExperience: p.ProjectExperience,
		Skills: p.Skills,
		CreatedAt: p.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: p.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *CandidateServer) GetProfile(ctx context.Context, req *pb.GetProfileRequest) (*pb.GetProfileResponse, error) {
	profile, err := s.svc.GetProfile(req.UserId)
	if err != nil {
		return &pb.GetProfileResponse{Code: 500, Message: err.Error()}, nil
	}
	if profile == nil {
		return &pb.GetProfileResponse{Code: 0, Message: "success"}, nil
	}
	return &pb.GetProfileResponse{Code: 0, Message: "success", Profile: profileToProto(profile)}, nil
}

func (s *CandidateServer) SaveProfile(ctx context.Context, req *pb.SaveProfileRequest) (*pb.SaveProfileResponse, error) {
	profile, err := s.svc.GetProfile(req.UserId)
	if err != nil {
		return &pb.SaveProfileResponse{Code: 500, Message: err.Error()}, nil
	}
	if profile == nil {
		profile = &model.CandidateProfile{UserID: req.UserId}
	}
	profile.RealName = req.RealName
	profile.Phone = req.Phone
	profile.Education = req.Education
	profile.University = req.University
	profile.Experience = req.Experience
	profile.ProjectExperience = req.ProjectExperience
	profile.Skills = req.Skills

	if err := s.svc.SaveProfile(profile); err != nil {
		code := int32(500)
		if strings.Contains(err.Error(), "必填") {
			code = 401
		}
		return &pb.SaveProfileResponse{Code: code, Message: err.Error()}, nil
	}
	return &pb.SaveProfileResponse{Code: 0, Message: "success"}, nil
}
