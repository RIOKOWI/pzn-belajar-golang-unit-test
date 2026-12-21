package service

import (
	"errors"
	"pzn-belajar-golang-unit-test/entity"
	"pzn-belajar-golang-unit-test/repository"
)

type CategoryService struct {
	Repository repository.CategoryRepository
}

func (service CategoryService) Get(id string) (*entity.Category, error) { // membuat func Get dengan value receiver service dari CategoryRepository dengan balikan data entity dan error
	category := service.Repository.FindById(id)
	if category == nil { // jika data kategori kosong
		return category, errors.New("Category Not Found") // balikan data category kosong dan throw error 
	} else { // kalo ada
		return category, nil // balikin data kategori yang ada dan jangan throw error
	}

}