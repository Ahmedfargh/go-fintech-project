package repository

import (
	entities "go-tech/internals/Entities"
	interfaces "go-tech/internals/Interfaces/Repositories"

	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) interfaces.UserRepositoryInterface {
	return &UserRepository{DB: db}
}

func (r *UserRepository) CreateUser(user *entities.User) error {
	return r.DB.Create(user).Error
}
func (r *UserRepository) GetUserByID(id uint) (*entities.User, error) {
	var user entities.User
	if err := r.DB.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) UpdateUser(user *entities.User) error {
	return r.DB.Save(user).Error
}

func (r *UserRepository) DeleteUser(id uint) error {
	return r.DB.Delete(&entities.User{}, id).Error
}
