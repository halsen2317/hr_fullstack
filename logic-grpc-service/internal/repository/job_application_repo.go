package repository

import "logic-grpc-service/internal/model"

type JobApplicationRepository struct{}

func NewJobApplicationRepository() *JobApplicationRepository {
	return &JobApplicationRepository{}
}

func (r *JobApplicationRepository) Create(app *model.JobApplication) error {
	return DB.Create(app).Error
}

func (r *JobApplicationRepository) Exists(jobID, candidateID int64) (bool, error) {
	var count int64
	err := DB.Model(&model.JobApplication{}).
		Where("job_id = ? AND candidate_id = ?", jobID, candidateID).
		Count(&count).Error
	return count > 0, err
}

func (r *JobApplicationRepository) ListByHR(hrID, jobID int64, page, pageSize int) ([]model.JobApplication, int64, error) {
	var apps []model.JobApplication
	var total int64

	query := DB.Model(&model.JobApplication{}).
		Joins("JOIN jobs ON jobs.id = job_applications.job_id").
		Where("jobs.hr_id = ?", hrID)
	if jobID > 0 {
		query = query.Where("job_applications.job_id = ?", jobID)
	}
	query.Count(&total)

	err := query.Order("job_applications.created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&apps).Error
	return apps, total, err
}

func (r *JobApplicationRepository) CountByJob(jobID int64) (int64, error) {
	var count int64
	err := DB.Model(&model.JobApplication{}).Where("job_id = ?", jobID).Count(&count).Error
	return count, err
}

func (r *JobApplicationRepository) TotalCount() (int64, error) {
	var count int64
	err := DB.Model(&model.JobApplication{}).Count(&count).Error
	return count, err
}

func (r *JobApplicationRepository) CountByHR(hrID int64) (int64, error) {
	var count int64
	err := DB.Model(&model.JobApplication{}).
		Joins("JOIN jobs ON jobs.id = job_applications.job_id").
		Where("jobs.hr_id = ?", hrID).
		Count(&count).Error
	return count, err
}
