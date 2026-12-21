package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M){ // hanya di jalankan sekali per 1 package
	// before 
	fmt.Println("Connect to Database");

	m.Run() // untuk running semua unit test

	fmt.Println("End Test");
}

func TestHellowWorld(t *testing.T) { // nama test harus diawali dengan Test dan include param pointer testing, juga tidak boleh mengembalikan return value
	testRio := HelloWorld("Rio") // kirim param name
	if testRio != "Hello Rio" { // kalo hasilnya gak sesuai dengan param yang kita kirim
		panic("Hasilnya Bukan Hello Rio") // kasih panic/berhentiin program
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
		panic("Hasilnya Bukan Hello Coy") // kasih panic/berhentiin program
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



func TestHellowWorldFail(t *testing.T) { // nama test harus diawali dengan Test dan include param pointer testing, juga tidak boleh mengembalikan return value
	testRio := HelloWorld("Coy") // kirim param name
	if testRio != "He Coy" { // kalo hasilnya gak sesuai dengan param yang kita kirim
		t.Fail() // kasih failed tapi lanjut kode program
	}

	fmt.Println("Unit Test nya sih gagal")
}

func TestHellowWorldFailNow(t *testing.T) { // nama test harus diawali dengan Test dan include param pointer testing, juga tidak boleh mengembalikan return value
	testRio := HelloWorld("Coy") // kirim param name
	if testRio != "He Coy" { // kalo hasilnya gak sesuai dengan param yang kita kirim
		t.FailNow() // code program selnjutnya gak di execute
	}
	
	fmt.Println("Wah gagal")
}


// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v -run TestHellowWorldFail
// === RUN   TestHellowWorldFail
// Unit Test nya sih gagal {MASIH DI EXECUTE}
// --- FAIL: TestHellowWorldFail (0.00s)
// === RUN   TestHellowWorldFailNow
// --- FAIL: TestHellowWorldFailNow (0.00s) {GAK LANJUT}
// FAIL
// exit status 1
// FAIL    pzn-belajar-golang-unit-test/helper     0.758s


func TestHellowWorldError(t *testing.T) { // nama test harus diawali dengan Test dan include param pointer testing, juga tidak boleh mengembalikan return value
	testRio := HelloWorld("Coy") // kirim param name
	if testRio != "He Coy" { // kalo hasilnya gak sesuai dengan param yang kita kirim
		t.Error("Error nih hasilnya") // sama kayak t.Fail() tapi bisa kirim argument
	}

	fmt.Println("Unit Test nya sih gagal")
}

// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v -run=TestHellowWorldError
// === RUN   TestHellowWorldError
//     hello_world_test.go:100: Error nih hasilnya
// Unit Test nya sih gagal
// --- FAIL: TestHellowWorldError (0.00s)
// FAIL
// exit status 1
// FAIL    pzn-belajar-golang-unit-test/helper     0.755s

func TestHellowWorldFatal(t *testing.T) { // nama test harus diawali dengan Test dan include param pointer testing, juga tidak boleh mengembalikan return value
	testRio := HelloWorld("Coy") // kirim param name
	if testRio != "He Coy" { // kalo hasilnya gak sesuai dengan param yang kita kirim
		t.Fatal("Error gamau lanjut ah") // sama kayak t.FailNow() tapi bisa kirim argumen
	}
	
	fmt.Println("Wah gagal")
}

// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v -run=TestHellowWorldFatal
// === RUN   TestHellowWorldFatal
//     hello_world_test.go:118: Error gamau lanjut ah
// --- FAIL: TestHellowWorldFatal (0.00s)
// FAIL
// exit status 1
// FAIL    pzn-belajar-golang-unit-test/helper     0.795s


func TestHellowWorldAssertion(t *testing.T) { // nama test harus diawali dengan Test dan include param pointer testing, juga tidak boleh mengembalikan return value
	hasil := HelloWorld("t")
	assert.Equal(t, "Hello Bob", hasil, "Must be Hello Bob") // (t, "expect", hasil), kalo error akan balikin t.Fail()
	fmt.Println("Selesai")

}

// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v -run TestHellowWorldAssertion 
// === RUN   TestHellowWorldAssertion
//     hello_world_test.go:136: 
//                 Error Trace:    C:/Users/owi/pzn-belajar-golang-unit-test/helper/hello_world_test.go:136
//                 Error:          Not equal: 
//                                 expected: "Hello Bob"
//                                 actual  : "Hello t"
                            
//                                 Diff:
//                                 --- Expected
//                                 +++ Actual
//                                 @@ -1 +1 @@
//                                 -Hello Bob
//                                 +Hello t
//                 Test:           TestHellowWorldAssertion
//                 Messages:       Must be Hello Bob
// Selesai
// --- FAIL: TestHellowWorldAssertion (0.00s)
// FAIL
// exit status 1
// FAIL    pzn-belajar-golang-unit-test/helper     1.179s
// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> 


func TestHellowWorldRequire(t *testing.T) { // nama test harus diawali dengan Test dan include param pointer testing, juga tidak boleh mengembalikan return value
	hasil := HelloWorld("t")
	require.Equal(t, "Hello Bob", hasil, "Must be Hello Bob") // (t, "expect", hasil), kalo error akan balikin t.FailNow()
	fmt.Println("gw gak di eksekusi")

}

// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v -run TestHellowWorldRequire  
// === RUN   TestHellowWorldRequire
//     hello_world_test.go:168: 
//                 Error Trace:    C:/Users/owi/pzn-belajar-golang-unit-test/helper/hello_world_test.go:168
//                 Error:          Not equal: 
//                                 expected: "Hello Bob"
//                                 actual  : "Hello t"
                            
//                                 Diff:
//                                 --- Expected
//                                 +++ Actual
//                                 @@ -1 +1 @@
//                                 -Hello Bob
//                                 +Hello t
//                 Test:           TestHellowWorldRequire
//                 Messages:       Must be Hello Bob
// --- FAIL: TestHellowWorldRequire (0.00s)
// FAIL
// exit status 1
// FAIL    pzn-belajar-golang-unit-test/helper     1.338s
// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> 


func TestSkip(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Gabisa Run di Windows")
	}

	result := HelloWorld("Yo")
	require.Equal(t, "Hello Yo", result)
}

// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v -run TestSkip
// === RUN   TestSkip
//     hello_world_test.go:200: Gabisa Run di Windows
// --- SKIP: TestSkip (0.00s)
// PASS
// ok      pzn-belajar-golang-unit-test/helper     1.223s


func TestSub(t *testing.T){
	// test di dalem test
	t.Run("Rio", func(t *testing.T){
		yo := HelloWorld("Rio")
		assert.Equal(t, "Hello Rio", yo, "harusnya Hello Rio")
	})

	t.Run("Achyar", func(t *testing.T){
		ach := HelloWorld("Achya")
		require.Equal(t, "Hello Achyar", ach, "harusnya Hello Achyar")
	})
}

// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v --run=TestSub
// Connect to Database
// === RUN   TestSub
// === RUN   TestSub/Rio
// === RUN   TestSub/Achyar
//     hello_world_test.go:232: 
//                 Error Trace:    C:/Users/owi/pzn-belajar-golang-unit-test/helper/hello_world_test.go:232
//                 Error:          Not equal: 
//                                 expected: "Hello Achyar"
//                                 actual  : "Hello Achya"
                            
//                                 Diff:
//                                 --- Expected
//                                 +++ Actual
//                                 @@ -1 +1 @@
//                                 -Hello Achyar
//                                 +Hello Achya
//                 Test:           TestSub/Achyar
//                 Messages:       harusnya Hello Achyar
// --- FAIL: TestSub (0.00s)
//     --- PASS: TestSub/Rio (0.00s)
//     --- FAIL: TestSub/Achyar (0.00s)
// FAIL
// End Test
// exit status 1
// FAIL    pzn-belajar-golang-unit-test/helper     1.077s


// HANYA RUN SUBTEST NYA AJA
// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v --run=TestSub/Rio
// Connect to Database
// === RUN   TestSub
// === RUN   TestSub/Rio
// --- PASS: TestSub (0.00s)
//     --- PASS: TestSub/Rio (0.00s)
// PASS
// End Test
// ok      pzn-belajar-golang-unit-test/helper     1.316s



// TEST TABLE
func TestTable (t *testing.T){
	tests := []struct{ // bikin tipe data struct yang menyimpan data ke dalam slice
		name string
		request string
		expected string
	}{
		{ // isi data ke slice untuk di test 
			name: "TestHelloWorld(Rio)",
			request: "Rio",
			expected: "Hello Rio",
		},
		{
			name: "TestHelloWorld(Bob)",
			request: "Bob",
			expected: "Hello Bob",
		},
		{
			name: "TestHelloWorld(Zeus)",
			request: "Zeus",
			expected: "Hello Zeus",
		},
	}

	for _, test := range tests { // membuat iterasi test untuk data di dalam slice
		t.Run(test.name, func(t *testing.T){ // ambil nama sub test dari iterasi + field name di slice
			hasil := HelloWorld(test.request) // ambil request dari iterasi + field reuqest di slice
			assert.Equal(t, test.expected, hasil, "Must Be " + test.name); // ambil expected dari iterasi + field expected dari slice
		})
	}
}


// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v --run=TestTable
// Connect to Database
// === RUN   TestTable
// === RUN   TestTable/TestHelloWorld(Rio)
// === RUN   TestTable/TestHelloWorld(Bob)
// === RUN   TestTable/TestHelloWorld(Zeus)
// --- PASS: TestTable (0.00s)
//     --- PASS: TestTable/TestHelloWorld(Rio) (0.00s)
//     --- PASS: TestTable/TestHelloWorld(Bob) (0.00s)
//     --- PASS: TestTable/TestHelloWorld(Zeus) (0.00s)
// PASS
// End Test
// ok      pzn-belajar-golang-unit-test/helper     1.040s



func BenchmarkHelloWorld(b *testing.B) {
	for i := 0; i < b.N; i++ { // ulangin terus sampai N yang sudah di tentukan oleh benchmark
		HelloWorld("Rio");
	}
	
}

// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v -run=NotMathUnitTest -bench=BenchmarkHelloWorld {running unit test yang gak ada}
// Connect to Database
// goos: windows
// goarch: amd64
// pkg: pzn-belajar-golang-unit-test/helper
// cpu: Intel(R) Core(TM) i5-5200U CPU @ 2.20GHz
// BenchmarkHelloWorld
// BenchmarkHelloWorld-4           35513570                36.41 ns/op {iterasi sebanyak 35513570, dan performa 36.41 nano second/operasi}
// PASS
// End Test
// ok      pzn-belajar-golang-unit-test/helper     2.590s


func BenchmarkHelloWorldSub(b *testing.B) {
	b.Run("Rio", func(b *testing.B){
		for i := 0; i < b.N; i++ { // ulangin terus sampai N yang sudah di tentukan oleh benchmark
			HelloWorld("Rio");
		}
	})
	b.Run("Achyar", func(b *testing.B){
		for i := 0; i < b.N; i++ { // ulangin terus sampai N yang sudah di tentukan oleh benchmark
			HelloWorld("Achyar");
		}
	})

	// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v -run=cungpret -bench=BenchmarkHelloWorldSub/Achyar {kalau mau menjalankan 1 sub benchamrk saja}
	// Connect to Database
	// goos: windows
	// goarch: amd64
	// pkg: pzn-belajar-golang-unit-test/helper
	// cpu: Intel(R) Core(TM) i5-5200U CPU @ 2.20GHz
	// BenchmarkHelloWorldSub
	// BenchmarkHelloWorldSub/Achyar
	// BenchmarkHelloWorldSub/Achyar-4                 42411968                28.82 ns/op
	// PASS
	// End Test
	// ok      pzn-belajar-golang-unit-test/helper     2.231s
	
}


func BenchmarkHelloWorldTable(b *testing.B) {
	benchmarks := []struct {
		name string
		request string
	}{
		{
			name: "Bench(Kowi)",
			request: "Kowi",
		},
		{
			name: "Bench(Resbob)",
			request: "Muhamad Adimas Fidaus",
		},
		{
			name: "Bench(Y)",
			request: "Ye",
		},
	}

	for _, bench := range benchmarks {
		b.Run(bench.name, func(b *testing.B){
			for i := 0; i < b.N; i++ { // ulangin terus sampai N yang sudah di tentukan oleh benchmark
				HelloWorld(bench.request);
			}
		})
	}
	
}

// PS C:\Users\owi\pzn-belajar-golang-unit-test\helper> go test -v -run=NotMathUnitTest -bench=BenchmarkHelloWorldTable
// Connect to Database
// goos: windows
// goarch: amd64
// pkg: pzn-belajar-golang-unit-test/helper
// cpu: Intel(R) Core(TM) i5-5200U CPU @ 2.20GHz
// BenchmarkHelloWorldTable
// BenchmarkHelloWorldTable/Bench(Kowi)
// BenchmarkHelloWorldTable/Bench(Kowi)-4          34388683                30.33 ns/op
// BenchmarkHelloWorldTable/Bench(Resbob)
// BenchmarkHelloWorldTable/Bench(Resbob)-4        41630384                31.31 ns/op
// BenchmarkHelloWorldTable/Bench(Y)
// BenchmarkHelloWorldTable/Bench(Y)-4             43377349                32.93 ns/op
// PASS
// End Test
// ok      pzn-belajar-golang-unit-test/helper     5.894s