package models

import (
	"gorm.io/gorm"
)

type Room struct {
	gorm.Model
	Name        string `gorm:"not null"`
	Private     bool   `gorm:"default:false"`
	LastActive  int64  `gorm:"not null"`
	OwnerID    uint `gorm:"not null"`
}