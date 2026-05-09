package interfaces

import (
	entities "go-tech/internals/Entities"
)

type UserRepositoryInterface interface {
	CreateUser(user *entities.User) error
	GetUserByID(id uint) (*entities.User, error)
	UpdateUser(user *entities.User) error
	DeleteUser(id uint) error
}
