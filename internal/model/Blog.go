package model

import "time"

type Blog struct {
	ID        uint   `gorm:"primary_key"`
	Title     string `gorm:"type:varchar(64);"`
	Body      string `gorm:"type:text;"`
	UserId    uint   `gorm:"type:uint"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
