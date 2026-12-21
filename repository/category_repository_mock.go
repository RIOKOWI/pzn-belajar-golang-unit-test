package repository

import (
	"pzn-belajar-golang-unit-test/entity"
	"github.com/stretchr/testify/mock"
)

type CategoryRepositoryMock struct { // mock untuk menggantikan repository asli
	Mock mock.Mock
}

func (repository *CategoryRepositoryMock) FindById(id string) (*entity.Category) { // implement FindById dengan receiver repository mock dan return data dari entity category
	arguments := repository.Mock.Called(id) // catat panggilan by id
	if arguments.Get(0) == nil { // jika data nya kosong 
		return nil // kembalikan kosong
	} else { // jika data nya ada
		category := arguments.Get(0).(entity.Category) // ubah interface ke entity category
		return &category // dan kembalikan data nya sebagai pointer
	}
}