package repository

import (
	entities "go-tech/internals/Entities"
	interfaces "go-tech/internals/Interfaces/Repositories"

	"gorm.io/gorm"
)

type CityRepository struct {
	DB *gorm.DB
}

func NewCityRepository(db *gorm.DB) interfaces.CityRepositoryInterface {
	return &CityRepository{DB: db}
}

func (r *CityRepository) CreateCity(city *entities.City) error {
	return r.DB.Create(city).Error
}

func (r *CityRepository) GetCityByID(id uint) (*entities.City, error) {
	var city entities.City
	if err := r.DB.First(&city, id).Error; err != nil {
		return nil, err
	}
	return &city, nil
}
func (r *CityRepository) UpdateCity(city *entities.City) error {
	return r.DB.Save(city).Error
}

func (r *CityRepository) DeleteCity(id uint) error {
	return r.DB.Delete(&entities.City{}, id).Error
}
