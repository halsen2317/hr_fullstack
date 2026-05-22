package service

import (
	"errors"

	"logic-grpc-service/internal/model"
	"logic-grpc-service/internal/repository"

	"gorm.io/gorm"
)

type CandidateService struct {
	profileRepo *repository.CandidateProfileRepository
}

func NewCandidateService() *CandidateService {
	return &CandidateService{profileRepo: repository.NewCandidateProfileRepository()}
}

func (s *CandidateService) GetProfile(userID int64) (*model.CandidateProfile, error) {
	profile, err := s.profileRepo.FindByUserID(userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return profile, err
}

func (s *CandidateService) SaveProfile(profile *model.CandidateProfile) error {
	if profile.RealName == "" || profile.Phone == "" || profile.Education == "" ||
		profile.University == "" || profile.Experience == "" ||
		profile.ProjectExperience == "" || profile.Skills == "" {
		return errors.New("所有字段均为必填项，请完善后提交")
	}
	return s.profileRepo.Save(profile)
}
