package helper

import "testing"

func TestHellowWorld(t *testing.T) { // nama test harus diawali dengan Test dan include param pointer testing, juga tidak boleh mengembalikan return value
	testRio := HelloWorld("Rio") // kirim param name
	if testRio != "Hello Rio" { // kalo hasilnya gak sesuai dengan param yang kita kirim
		panic("Hasilnya Bukan Hello Rio") // kasih panic/error
	}
}

// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test
// PASS
// ok      pzn-belajar-golang-unit-test/helper     0.792s
// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test
// --- FAIL: TestHellowWorld (0.00s)
// panic: Hasilnya Bukan Hello Rio [recovered, repanicked]

// goroutine 7 [running]:
// testing.tRunner.func1.2({0x7ff739c27400, 0x7ff739c6c010})
//         C:/Program Files/Go/src/testing/testing.go:1974 +0x239
// testing.tRunner.func1()
//         C:/Program Files/Go/src/testing/testing.go:1977 +0x349
// panic({0x7ff739c27400?, 0x7ff739c6c010?})
//         C:/Program Files/Go/src/runtime/panic.go:860 +0x13a
// pzn-belajar-golang-unit-test/helper.TestHellowWorld(0x28874f7a8400?)
//         C:/Users/owi/pzn-belajar-golang-unit-test/helper/hello_world_test.go:8 +0x65
// testing.tRunner(0x28874f7a8400, 0x7ff739c6a6d8)
//         C:/Program Files/Go/src/testing/testing.go:2036 +0xc3
// created by testing.(*T).Run in goroutine 1
//         C:/Program Files/Go/src/testing/testing.go:2101 +0x4a9
// exit status 2
// FAIL    pzn-belajar-golang-unit-test/helper     0.785s


// VERBOSE/detail test
// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v
// === RUN   TestHellowWorld
// --- PASS: TestHellowWorld (0.00s)
// PASS
// ok      pzn-belajar-golang-unit-test/helper     0.912s


func TestHellowWorldCoy(t *testing.T) { // nama test harus diawali dengan Test dan include param pointer testing, juga tidak boleh mengembalikan return value
	testRio := HelloWorld("Coy") // kirim param name
	if testRio != "Hello Coy" { // kalo hasilnya gak sesuai dengan param yang kita kirim
		panic("Hasilnya Bukan Hello Coy") // kasih panic/error
	}
}

// RUN 1 UNIT TEST FUNC DOANG
// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v -run TestHellowWorldCoy
// === RUN   TestHellowWorldCoy
// --- PASS: TestHellowWorldCoy (0.00s)
// PASS
// ok      pzn-belajar-golang-unit-test/helper     0.772s

// run semua unit test without enter the directory
// PS C:\Users\owi\pzn-belajar-golang-unit-test> go test ./...
// ok      pzn-belajar-golang-unit-test/helper     0.761s