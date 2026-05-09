package entities

import "gorm.io/gorm"

type ModelHasRole struct {
	gorm.Model
	RoleID    uint   `gorm:"not null"`
	ModelType string `gorm:"size:255;not null"`
	ModelID   uint   `gorm:"not null"`
	Role      Role   `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
