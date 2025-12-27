package model

import "time"

type User struct {
	ID        uint   `gorm:"primary_key"`
	Username  string `gorm:"type:varchar(64);unique;not null"`
	Password  string `gorm:"type:varchar(128);not null"`
	CreatedAt time.Time
}
