package entities

import "gorm.io/gorm"

type RoleHasPermission struct {
	gorm.Model
	RoleID       uint       `gorm:"not null"`
	PermissionID uint       `gorm:"not null"`
	Role         Role       `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Permission   Permission `gorm:"foreignKey:PermissionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
