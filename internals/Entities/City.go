package entities

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type City struct {
	gorm.Model
	Name      datatypes.JSON `gorm:"size:255;not null"`
	Code      string         `gorm:"size:10;unique;not null"`
	CountryID uint
	Country   Country `gorm:"foreignKey:CountryID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}
