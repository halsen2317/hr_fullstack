package model

import "time"

type CandidateProfile struct {
	ID                 int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID             int64     `gorm:"uniqueIndex;not null" json:"user_id"`
	RealName           string    `gorm:"type:varchar(64);not null;default:''" json:"real_name"`
	Phone              string    `gorm:"type:varchar(20);not null;default:''" json:"phone"`
	Education          string    `gorm:"type:varchar(32);not null;default:''" json:"education"`
	University         string    `gorm:"type:varchar(128);not null;default:''" json:"university"`
	Experience         string    `gorm:"type:text" json:"experience"`
	ProjectExperience  string    `gorm:"type:text" json:"project_experience"`
	Skills             string    `gorm:"type:text" json:"skills"`
	CreatedAt          time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (CandidateProfile) TableName() string { return "candidate_profiles" }
