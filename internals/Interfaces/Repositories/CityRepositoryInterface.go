package interfaces

import (
	entities "go-tech/internals/Entities"
)

type CityRepositoryInterface interface {
	CreateCity(city *entities.City) error
	GetCityByID(id uint) (*entities.City, error)
	UpdateCity(city *entities.City) error
	DeleteCity(id uint) error
}
