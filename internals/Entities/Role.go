package entities

import "gorm.io/gorm"

type Role struct {
	gorm.Model
	Name string `gorm:"size:255;unique;not null"`
	Type string `gorm:"size:255;not null"`
}
