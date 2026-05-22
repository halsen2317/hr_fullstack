package service

import (
	"errors"

	"logic-grpc-service/internal/model"
	"logic-grpc-service/internal/repository"

	"gorm.io/gorm"
)

type ApplicationService struct {
	appRepo     *repository.JobApplicationRepository
	jobRepo     *repository.JobRepository
	profileRepo *repository.CandidateProfileRepository
	resumeRepo  *repository.ResumeRepository
}

func NewApplicationService() *ApplicationService {
	return &ApplicationService{
		appRepo:     repository.NewJobApplicationRepository(),
		jobRepo:     repository.NewJobRepository(),
		profileRepo: repository.NewCandidateProfileRepository(),
		resumeRepo:  repository.NewResumeRepository(),
	}
}

func (s *ApplicationService) Apply(jobID, candidateID int64) error {
	_, err := s.jobRepo.FindByID(jobID)
	if err != nil {
		return errors.New("岗位不存在")
	}

	profile, err := s.profileRepo.FindByUserID(candidateID)
	if err != nil || profile == nil {
		return errors.New("请先完善个人资料后再投递")
	}
	if profile.RealName == "" || profile.Phone == "" {
		return errors.New("请完善姓名和联系电话后再投递")
	}

	_, err = s.resumeRepo.FindByUserID(candidateID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("请先上传简历后再投递")
		}
		return err
	}

	exists, err := s.appRepo.Exists(jobID, candidateID)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("您已投递过该岗位")
	}

	app := &model.JobApplication{JobID: jobID, CandidateID: candidateID, Status: 1}
	return s.appRepo.Create(app)
}

func (s *ApplicationService) ListByHR(hrID, jobID int64, page, pageSize int) ([]model.JobApplication, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}
	return s.appRepo.ListByHR(hrID, jobID, page, pageSize)
}

func (s *ApplicationService) CheckApplied(jobID, candidateID int64) (bool, error) {
	return s.appRepo.Exists(jobID, candidateID)
}
