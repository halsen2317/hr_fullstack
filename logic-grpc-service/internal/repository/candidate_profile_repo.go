package repository

import "logic-grpc-service/internal/model"

type CandidateProfileRepository struct{}

func NewCandidateProfileRepository() *CandidateProfileRepository {
	return &CandidateProfileRepository{}
}

func (r *CandidateProfileRepository) FindByUserID(userID int64) (*model.CandidateProfile, error) {
	var profile model.CandidateProfile
	err := DB.Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *CandidateProfileRepository) Save(profile *model.CandidateProfile) error {
	return DB.Save(profile).Error
}
