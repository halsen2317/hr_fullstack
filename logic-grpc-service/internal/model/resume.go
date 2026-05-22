package model

import "time"

type Resume struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"index;not null" json:"user_id"`
	OSSKey    string    `gorm:"type:varchar(256);not null" json:"oss_key"`
	FileName  string    `gorm:"type:varchar(256);not null" json:"file_name"`
	FileSize  int64     `gorm:"type:bigint;not null" json:"file_size"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Resume) TableName() string { return "resumes" }
