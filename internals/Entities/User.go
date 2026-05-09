package entities

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name       string    `gorm:"size:255;not null"`
	Email      string    `gorm:"size:255;unique;not null"`
	Password   string    `gorm:"size:255;not null"`
	Phone      string    `gorm:"size:20"`
	NationalID string    `gorm:"size:20;unique"`
	PhotoURL   string    `gorm:"size:255"`
	JobTitle   string    `gorm:"size:100"`
	BirthDate  time.Time `gorm:"type:date"`
	CityID     uint
	City       City `gorm:"foreignKey:CityID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}
