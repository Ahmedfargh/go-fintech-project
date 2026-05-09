package repository

import (
	entities "go-tech/internals/Entities"
	interfaces "go-tech/internals/Interfaces/Repositories"

	"gorm.io/gorm"
)

type CountryRepository struct {
	DB *gorm.DB
}

func NewCountryRepository(db *gorm.DB) interfaces.CountryRepositoryInterface {
	return &CountryRepository{DB: db}
}

func (r *CountryRepository) CreateCountry(country *entities.Country) error {
	return r.DB.Create(country).Error
}

func (r *CountryRepository) GetCountryByID(id uint) (*entities.Country, error) {
	var country entities.Country
	if err := r.DB.First(&country, id).Error; err != nil {
		return nil, err
	}
	return &country, nil
}

func (r *CountryRepository) UpdateCountry(country *entities.Country) error {
	return r.DB.Save(country).Error
}

func (r *CountryRepository) DeleteCountry(id uint) error {
	return r.DB.Delete(&entities.Country{}, id).Error
}
