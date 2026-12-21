package service

import (
	"pzn-belajar-golang-unit-test/entity"
	"pzn-belajar-golang-unit-test/repository"
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)
	

var categoryRepository = &repository.CategoryRepositoryMock{Mock: mock.Mock{}} // variabel untuk menyimpan repository mock dengan memori yang sama untuk menyimpan data mock
var categoryService = CategoryService{Repository: categoryRepository} // variabel untuk menyimpan service dari Category service 


func TestMockNotFound (t *testing.T) {
	categoryRepository.Mock.On("FindById", "1").Return(nil) // panggil variabel categoryRepository yang mengandung Mock ketika ("method", "param").kembalikan(data kosong)

	category, err := categoryService.Get("1"); // panggil category service dan kirim parameter 
	assert.Nil(t, category) // cek data nill oke, karena memang mengembalikan data nil
	assert.NotNil(t, err) // cek data jika tidak nil kembalikan error
	

}		

// PS C:\Users\owi\pzn-belajar-golang-unit-test\service> go test -v
// === RUN   TestMockNotFound
// --- PASS: TestMockNotFound (0.00s)
// PASS
// ok      pzn-belajar-golang-unit-test/service    1.015s


func TestFound(t *testing.T) {
	category := entity.Category{
		Id: "2",
		Name: "yoyoi",
	}

	categoryRepository.Mock.On("FindById", "2").Return(category)
	categoryFound, err := categoryService.Get("2")
	assert.Nil(t, err) // cek data nill, return error karna data nya ada
	assert.NotNil(t, categoryFound) // cek data jika tidak nil kembalikan data yang ada, karna data nya ada
	assert.Equal(t, category.Id, categoryFound.Id)
	assert.Equal(t, category.Name, categoryFound.Name)

}

// PS C:\Users\owi\pzn-belajar-golang-unit-test\service> go test -v
// === RUN   TestMockNotFound
// --- PASS: TestMockNotFound (0.00s)
// === RUN   TestFound
// --- PASS: TestFound (0.00s)
// PASS
// ok      pzn-belajar-golang-unit-test/service    1.110s