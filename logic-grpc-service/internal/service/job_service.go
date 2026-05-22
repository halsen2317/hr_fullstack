package service

import (
	"errors"

	"logic-grpc-service/internal/model"
	"logic-grpc-service/internal/repository"
)

type JobService struct {
	jobRepo *repository.JobRepository
}

func NewJobService() *JobService {
	return &JobService{jobRepo: repository.NewJobRepository()}
}

func (s *JobService) Create(hrID int64, title, description string) (int64, error) {
	if title == "" {
		return 0, errors.New("岗位标题不能为空")
	}
	job := &model.Job{HRID: hrID, Title: title, Description: description, Status: 1}
	if err := s.jobRepo.Create(job); err != nil {
		return 0, err
	}
	return job.ID, nil
}

func (s *JobService) Update(jobID, hrID int64, title, description string, status int32) error {
	job, err := s.jobRepo.FindByID(jobID)
	if err != nil {
		return errors.New("岗位不存在")
	}
	if job.HRID != hrID {
		return errors.New("无权操作他人岗位")
	}
	if title != "" {
		job.Title = title
	}
	job.Description = description
	if status == 1 || status == 2 {
		job.Status = status
	}
	return s.jobRepo.Update(job)
}

func (s *JobService) Offline(jobID, hrID int64) error {
	job, err := s.jobRepo.FindByID(jobID)
	if err != nil {
		return errors.New("岗位不存在")
	}
	if job.HRID != hrID {
		return errors.New("无权操作他人岗位")
	}
	job.Status = 2
	return s.jobRepo.Update(job)
}

func (s *JobService) GetDetail(jobID int64) (*model.Job, error) {
	return s.jobRepo.FindByID(jobID)
}

func (s *JobService) ListByHR(hrID int64, page, pageSize int) ([]model.Job, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}
	return s.jobRepo.ListByHR(hrID, page, pageSize)
}

func (s *JobService) ListPublished(page, pageSize int) ([]model.Job, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}
	return s.jobRepo.ListPublished(page, pageSize)
}
