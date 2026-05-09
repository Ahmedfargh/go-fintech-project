package entities

import "gorm.io/gorm"

type Permission struct {
	gorm.Model
	Name string `gorm:"size:255;unique;not null"`
}
