package repository

import "logic-grpc-service/internal/model"

type JobRepository struct{}

func NewJobRepository() *JobRepository { return &JobRepository{} }

func (r *JobRepository) Create(job *model.Job) error {
	return DB.Create(job).Error
}

func (r *JobRepository) Update(job *model.Job) error {
	return DB.Save(job).Error
}

func (r *JobRepository) FindByID(id int64) (*model.Job, error) {
	var job model.Job
	err := DB.First(&job, id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *JobRepository) ListByHR(hrID int64, page, pageSize int) ([]model.Job, int64, error) {
	var jobs []model.Job
	var total int64

	query := DB.Model(&model.Job{}).Where("hr_id = ?", hrID)
	query.Count(&total)

	err := query.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&jobs).Error
	return jobs, total, err
}

func (r *JobRepository) ListPublished(page, pageSize int) ([]model.Job, int64, error) {
	var jobs []model.Job
	var total int64

	query := DB.Model(&model.Job{}).Where("status = ?", 1)
	query.Count(&total)

	err := query.Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&jobs).Error
	return jobs, total, err
}
