package model

import "time"

type JobApplication struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	JobID       int64     `gorm:"index;not null" json:"job_id"`
	CandidateID int64     `gorm:"index;not null" json:"candidate_id"`
	Status      int32     `gorm:"type:tinyint;not null;default:1;comment:1=applied" json:"status"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (JobApplication) TableName() string { return "job_applications" }
