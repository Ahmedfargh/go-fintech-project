package interfaces

import (
	entities "go-tech/internals/Entities"
)

type CountryRepositoryInterface interface {
	CreateCountry(country *entities.Country) error
	GetCountryByID(id uint) (*entities.Country, error)
	UpdateCountry(country *entities.Country) error
	DeleteCountry(id uint) error
}
