package services

import (
	entities "go-tech/internals/Entities"
)

type UserServiceInterface interface {
	CreateUser(user *entities.User) error
	GetUserByID(id uint) (*entities.User, error)
	UpdateUser(user *entities.User) error
	DeleteUser(id uint) error
}
