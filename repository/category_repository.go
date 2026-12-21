package repository

import "pzn-belajar-golang-unit-test/entity"

// repository = jembatan/kontrak akses data ke database
type CategoryRepository interface {
	FindById(id string) *entity.Category // membuat method dengan parameter yang mengembalikan data dari entity category dan bisa juga nl
}