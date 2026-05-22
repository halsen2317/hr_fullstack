package repository

import "logic-grpc-service/internal/model"

type ResumeRepository struct{}

func NewResumeRepository() *ResumeRepository { return &ResumeRepository{} }

func (r *ResumeRepository) Create(resume *model.Resume) error {
	return DB.Create(resume).Error
}

func (r *ResumeRepository) FindByUserID(userID int64) (*model.Resume, error) {
	var resume model.Resume
	err := DB.Where("user_id = ?", userID).First(&resume).Error
	if err != nil {
		return nil, err
	}
	return &resume, nil
}

func (r *ResumeRepository) FindByID(id int64) (*model.Resume, error) {
	var resume model.Resume
	err := DB.First(&resume, id).Error
	if err != nil {
		return nil, err
	}
	return &resume, nil
}
