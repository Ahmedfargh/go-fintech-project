package entities

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Country struct {
	gorm.Model
	Name datatypes.JSON `gorm:"size:255;not null"`
	Code string         `gorm:"size:10;unique;not null"`
}
