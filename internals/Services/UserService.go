package services

import (
	entities "go-tech/internals/Entities"
	Repositories "go-tech/internals/Interfaces/Repositories"
	interfaces "go-tech/internals/Interfaces/Services"
)

type UserService struct {
	UserRepository Repositories.UserRepositoryInterface
}

func NewUserService(userRepository Repositories.UserRepositoryInterface) interfaces.UserServiceInterface {
	return &UserService{UserRepository: userRepository}
}

func (s *UserService) CreateUser(user *entities.User) error {
	return s.UserRepository.CreateUser(user)
}

func (s *UserService) GetUserByID(id uint) (*entities.User, error) {
	return s.UserRepository.GetUserByID(id)
}

func (s *UserService) UpdateUser(user *entities.User) error {
	return s.UserRepository.UpdateUser(user)
}

func (s *UserService) DeleteUser(id uint) error {
	return s.UserRepository.DeleteUser(id)
}
