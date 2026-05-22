package model

import "time"

type AIChatRecord struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	HRID      int64     `gorm:"index;not null" json:"hr_id"`
	Role      string    `gorm:"type:varchar(16);not null;comment:user or assistant" json:"role"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (AIChatRecord) TableName() string { return "ai_chat_records" }
