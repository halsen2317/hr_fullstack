package repository

import "logic-grpc-service/internal/model"

type AIChatRecordRepository struct{}

func NewAIChatRecordRepository() *AIChatRecordRepository {
	return &AIChatRecordRepository{}
}

func (r *AIChatRecordRepository) Create(record *model.AIChatRecord) error {
	return DB.Create(record).Error
}

func (r *AIChatRecordRepository) ListByHR(hrID int64) ([]model.AIChatRecord, error) {
	var records []model.AIChatRecord
	err := DB.Where("hr_id = ?", hrID).Order("created_at ASC").Find(&records).Error
	return records, err
}
