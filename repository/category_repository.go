package repository

import "pzn-belajar-golang-unit-test/entity"

// repository = jembatan/kontrak ke database
type CategoryRepository interface {
	FindById(id string) *entity.Category
}