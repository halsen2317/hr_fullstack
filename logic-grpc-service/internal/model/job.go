package model

import "time"

type Job struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	HRID        int64     `gorm:"index;not null" json:"hr_id"`
	Title       string    `gorm:"type:varchar(128);not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Status      int32     `gorm:"type:tinyint;not null;default:1;comment:1=published,2=offline" json:"status"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Job) TableName() string { return "jobs" }
