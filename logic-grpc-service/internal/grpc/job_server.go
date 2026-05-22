package grpcserver

import (
	"context"
	"strings"

	"logic-grpc-service/internal/model"
	"logic-grpc-service/internal/service"
	pb "logic-grpc-service/proto/job"
)

type JobServer struct {
	pb.UnimplementedJobServiceServer
	svc *service.JobService
}

func NewJobServer() *JobServer {
	return &JobServer{svc: service.NewJobService()}
}

func jobToProto(j *model.Job) *pb.JobInfo {
	return &pb.JobInfo{
		Id: j.ID, HrId: j.HRID, Title: j.Title,
		Description: j.Description, Status: j.Status,
		CreatedAt: j.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: j.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *JobServer) CreateJob(ctx context.Context, req *pb.CreateJobRequest) (*pb.CreateJobResponse, error) {
	jobID, err := s.svc.Create(req.HrId, req.Title, req.Description)
	if err != nil {
		code := int32(500)
		if strings.Contains(err.Error(), "不能为空") {
			code = 401
		}
		return &pb.CreateJobResponse{Code: code, Message: err.Error()}, nil
	}
	return &pb.CreateJobResponse{Code: 0, Message: "success", JobId: jobID}, nil
}

func (s *JobServer) UpdateJob(ctx context.Context, req *pb.UpdateJobRequest) (*pb.UpdateJobResponse, error) {
	err := s.svc.Update(req.JobId, req.HrId, req.Title, req.Description, req.Status)
	if err != nil {
		code := int32(500)
		if strings.Contains(err.Error(), "无权") {
			code = 403
		}
		return &pb.UpdateJobResponse{Code: code, Message: err.Error()}, nil
	}
	return &pb.UpdateJobResponse{Code: 0, Message: "success"}, nil
}

func (s *JobServer) OfflineJob(ctx context.Context, req *pb.OfflineJobRequest) (*pb.OfflineJobResponse, error) {
	err := s.svc.Offline(req.JobId, req.HrId)
	if err != nil {
		code := int32(500)
		if strings.Contains(err.Error(), "无权") {
			code = 403
		}
		return &pb.OfflineJobResponse{Code: code, Message: err.Error()}, nil
	}
	return &pb.OfflineJobResponse{Code: 0, Message: "success"}, nil
}

func (s *JobServer) GetJobDetail(ctx context.Context, req *pb.GetJobDetailRequest) (*pb.GetJobDetailResponse, error) {
	job, err := s.svc.GetDetail(req.JobId)
	if err != nil {
		return &pb.GetJobDetailResponse{Code: 500, Message: "岗位不存在"}, nil
	}
	return &pb.GetJobDetailResponse{Code: 0, Message: "success", Job: jobToProto(job)}, nil
}

func (s *JobServer) ListHRJobs(ctx context.Context, req *pb.ListHRJobsRequest) (*pb.ListHRJobsResponse, error) {
	jobs, total, err := s.svc.ListByHR(req.HrId, int(req.Page), int(req.PageSize))
	if err != nil {
		return &pb.ListHRJobsResponse{Code: 500, Message: err.Error()}, nil
	}
	var list []*pb.JobInfo
	for i := range jobs {
		list = append(list, jobToProto(&jobs[i]))
	}
	return &pb.ListHRJobsResponse{Code: 0, Message: "success", Jobs: list, Total: total}, nil
}

func (s *JobServer) ListPublishedJobs(ctx context.Context, req *pb.ListPublishedJobsRequest) (*pb.ListPublishedJobsResponse, error) {
	jobs, total, err := s.svc.ListPublished(int(req.Page), int(req.PageSize))
	if err != nil {
		return &pb.ListPublishedJobsResponse{Code: 500, Message: err.Error()}, nil
	}
	var list []*pb.JobInfo
	for i := range jobs {
		list = append(list, jobToProto(&jobs[i]))
	}
	return &pb.ListPublishedJobsResponse{Code: 0, Message: "success", Jobs: list, Total: total}, nil
}
