package model

import "time"

type Comment struct {
	ID        uint   `gorm:"primary_key"`
	Message   string `gorm:"type:text;"`
	BlogId    uint   `gorm:"type:uint"`
	UserId    uint   `gorm:"type:uint"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
